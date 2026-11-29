"""Telegram bot and interactive systemd configuration."""
import fcntl
import getpass
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import socket
import subprocess
import sys
import tempfile
import time
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

DIRECTORY = Path("/etc/vps-manager-telegram")
CONFIG = DIRECTORY / "config.json"
SERVICE = "vps-manager-telegram.service"
UNIT = Path("/etc/systemd/system") / SERVICE
INTERVAL = 60
RELEASE_INTERVAL = 3600
METRICS = {"ram": "Оперативная память", "disk": "Корневой раздел"}
UNIT_TEMPLATE = """[Unit]
Description=VPS Manager Telegram bot
Wants=network-online.target
After=network-online.target

[Service]
Type=exec
ExecStart="{python}" -I "{worker}" run
LoadCredential=config.json:{config}
DynamicUser=yes
StateDirectory=vps-manager-telegram
ProtectSystem=strict
ProtectHome=yes
NoNewPrivileges=yes
Restart=on-failure
RestartSec=10

[Install]
WantedBy=multi-user.target
"""


class BotError(Exception):
    pass


class Telegram:
    def __init__(self, token):
        if not re.fullmatch(r"[0-9]+:[A-Za-z0-9_-]+", token):
            raise BotError("Проверьте формат токена BotFather.")
        self.token = token

    def call(self, method, wait=0, **data):
        request = Request(
            f"https://api.telegram.org/bot{self.token}/{method}",
            data=json.dumps(data).encode(),
            headers={"Content-Type": "application/json"},
        )
        try:
            with urlopen(request, timeout=wait + 10) as response:
                payload = json.load(response)
        except HTTPError as error:
            with error:
                code = error.code
            message = {
                401: "Telegram отклонил токен.",
                403: "Telegram запретил отправку. Проверьте, что бот не заблокирован.",
                404: "Telegram не распознал токен.",
                409: "Бот уже получает обновления в другом процессе или через webhook.",
            }.get(code, f"Telegram вернул HTTP {code}.")
            raise BotError(message) from None
        except (OSError, URLError, ValueError):
            raise BotError("Не удалось получить ответ от Telegram.") from None
        if not payload["ok"]:
            raise BotError(f"Telegram не выполнил {method}.")
        return payload["result"]

    def updates(self, offset, timeout):
        return self.call("getUpdates", wait=timeout, offset=offset,
                         allowed_updates=["message"], timeout=timeout)

    def send(self, chat_id, text):
        self.call("sendMessage", chat_id=chat_id, text=text)


def private_chat(message):
    chat = message.get("chat", {})
    sender = message.get("from", {})
    if (chat.get("type") == "private" and not sender.get("is_bot")
            and chat.get("id") == sender.get("id")):
        return chat.get("id")
    return None


def pair(bot, username):
    code = secrets.token_urlsafe(18)
    print(f"Шаг 2/3. Откройте https://t.me/{username} и отправьте боту в личном чате:")
    print(f"/start {code}")
    print("Ожидаю сообщение до двух минут. Ctrl+C отменяет подключение.", flush=True)
    deadline = time.monotonic() + 120
    offset = 0
    while time.monotonic() < deadline:
        timeout = max(0, min(15, int(deadline - time.monotonic())))
        for update in bot.updates(offset, timeout):
            offset = update["update_id"] + 1
            message = update.get("message", {})
            chat_id = private_chat(message)
            if chat_id is not None and message.get("text") == f"/start {code}":
                bot.send(chat_id, "Чат подтверждён. После завершения настройки отправьте /status.")
                return chat_id
    raise BotError("Время ожидания истекло. Запустите мастер снова.")


def server_metrics():
    disk = os.statvfs("/")
    used = disk.f_blocks - disk.f_bfree
    available = used + disk.f_bavail
    with open("/proc/meminfo") as stream:
        memory = {}
        for line in stream:
            name, value, *_ = line.split()
            memory[name.rstrip(":")] = int(value)
    return {
        "ram": 100 * (memory["MemTotal"] - memory["MemAvailable"]) / memory["MemTotal"],
        "disk": 100 * used / available if available else 0,
    }


def server_status():
    load = " / ".join(f"{value:.2f}" for value in os.getloadavg())
    with open("/proc/uptime") as stream:
        minutes = int(float(stream.read().split()[0])) // 60
    days, remainder = divmod(minutes, 1440)
    hours, minutes = divmod(remainder, 60)
    lines = [
        f"Сервер {socket.gethostname()}",
        f"Время работы: {days} д. {hours} ч. {minutes} мин.",
        f"Средняя нагрузка (1 / 5 / 15 мин): {load}",
    ]
    lines.extend(f"{METRICS[key]}: {value:.1f}%" for key, value in server_metrics().items())
    return "\n".join(lines)


def check_alerts(bot, config, active):
    for key, value in server_metrics().items():
        threshold = config["thresholds"][key]
        if not threshold:
            continue
        exceeded = value >= threshold
        if exceeded == active.get(key, False):
            continue
        state = "Порог превышен" if exceeded else "Показатель в норме"
        bot.send(config["chat_id"], f"{socket.gethostname()} — {state}\n"
                 f"{METRICS[key]}: {value:.1f}% (порог {threshold}%)")
        active[key] = exceeded


def version_parts(tag):
    if re.fullmatch(r"v?[0-9]+\.[0-9]+\.[0-9]+", tag):
        return tuple(map(int, tag.lstrip("v").split(".")))
    return ()


def check_release(bot, config, state_path):
    repo_url = config["repository"]
    prefix = f"{repo_url}/releases/tag/"
    try:
        with urlopen(f"{repo_url}/releases/latest", timeout=8) as response:
            release_url = response.geturl()
    except HTTPError as error:
        with error:
            if error.code == 404:
                return
        raise BotError(f"GitHub вернул HTTP {error.code} при проверке релиза.") from None
    except (OSError, ValueError):
        raise BotError("Не удалось проверить релиз VPS Manager на GitHub.") from None
    tag = release_url[len(prefix):] if release_url.startswith(prefix) else ""
    latest = version_parts(tag)
    installed = config["installed_version"]
    try:
        current = Path(config["version_file"]).read_text().strip()
        if version_parts(current):
            installed = current
    except OSError:
        pass
    if latest <= version_parts(installed):
        return

    previous = {}
    if state_path.exists():
        previous = json.loads(state_path.read_text())
    chat_id = config["chat_id"]
    if (previous.get("repository") == repo_url and previous.get("chat_id") == chat_id
            and latest <= version_parts(previous["tag"])):
        return
    bot.send(chat_id, f"Доступен релиз VPS Manager {tag}\n"
             f"Установленная версия: {installed}\n{release_url}")
    state = {"repository": repo_url, "chat_id": chat_id, "tag": tag}
    write_file(state_path, json.dumps(state).encode(), 0o600)


def run_bot():
    credential = Path(os.environ["CREDENTIALS_DIRECTORY"]) / "config.json"
    config = json.loads(credential.read_text())
    bot = Telegram(config["token"])
    chat_id = config["chat_id"]
    offset = 0
    active = {}
    next_check = 0
    next_release_check = 0
    while True:
        now = time.monotonic()
        if now >= next_check:
            next_check = now + INTERVAL
            try:
                check_alerts(bot, config, active)
            except BotError as error:
                print(error, file=sys.stderr, flush=True)
        if config.get("release_alerts") and now >= next_release_check:
            next_release_check = now + RELEASE_INTERVAL
            try:
                state_path = Path(os.environ["STATE_DIRECTORY"]) / "release.json"
                check_release(bot, config, state_path)
            except (BotError, OSError, ValueError) as error:
                print(f"Проверка релиза: {error}", file=sys.stderr, flush=True)
                next_release_check = now + INTERVAL
        try:
            for update in bot.updates(offset, 20):
                message = update.get("message", {})
                if private_chat(message) == chat_id:
                    command = message.get("text", "").strip().lower()
                    if command == "/status":
                        bot.send(chat_id, server_status())
                    elif command in ("/start", "/help"):
                        bot.send(chat_id, "Команда /status показывает состояние сервера.")
                offset = update["update_id"] + 1
        except BotError as error:
            print(error, file=sys.stderr, flush=True)
            time.sleep(10)


def systemctl(*args, check=True):
    return subprocess.run(["systemctl", *args], check=check).returncode == 0


def write_file(path, contents, mode):
    with tempfile.NamedTemporaryFile(dir=path.parent, delete=False) as stream:
        temporary = Path(stream.name)
        try:
            stream.write(contents)
            stream.close()
            temporary.chmod(mode)
            temporary.replace(path)
        finally:
            temporary.unlink(missing_ok=True)


def thresholds(defaults):
    result = {}
    for key, name in METRICS.items():
        default = defaults[key]
        while True:
            value = input(f"{name}, порог в % (0 — выкл.) [{default}]: ").strip()
            if not value:
                result[key] = default
                break
            if re.fullmatch(r"[0-9]{1,3}", value) and int(value) <= 100:
                result[key] = int(value)
                break
            print("Введите целое число от 0 до 100.")
    return result


def notification_settings(config):
    config["thresholds"] = thresholds(config.get("thresholds", {"ram": 90, "disk": 90}))
    default = config.get("release_alerts", True)
    label = "да" if default else "нет"
    while True:
        value = input(f"Уведомлять о релизах VPS Manager? (д/н) [{label}]: ").strip().lower()
        if value in ("", "д", "н", "y", "n"):
            config["release_alerts"] = default if not value else value in ("д", "y")
            return
        print("Введите д или н.")


def apply_config(config, repository):
    version_file = Path(__file__).resolve().parents[2] / "version.txt"
    config["version_file"] = str(version_file)
    config["installed_version"] = version_file.read_text().strip()
    config["repository"] = repository
    worker = DIRECTORY / "bot.py"
    unit = UNIT_TEMPLATE.format(python=sys.executable, worker=worker, config=CONFIG)
    files = {
        worker: (Path(__file__).read_bytes(), 0o644),
        UNIT: (unit.encode(), 0o644),
        CONFIG: (json.dumps(config).encode(), 0o600),
    }
    previous = {path: path.read_bytes() if path.exists() else None for path in files}
    enabled = systemctl("is-enabled", "--quiet", SERVICE, check=False)
    running = systemctl("is-active", "--quiet", SERVICE, check=False)
    try:
        for path, (contents, mode) in files.items():
            write_file(path, contents, mode)
        systemctl("daemon-reload")
        systemctl("restart", SERVICE)
        systemctl("enable", SERVICE)
        systemctl("is-active", "--quiet", SERVICE)
    except (OSError, subprocess.CalledProcessError, KeyboardInterrupt):
        if not enabled:
            systemctl("disable", SERVICE, check=False)
        systemctl("stop", SERVICE, check=False)
        for path, contents in previous.items():
            if contents is None:
                path.unlink(missing_ok=True)
            else:
                write_file(path, contents, files[path][1])
        systemctl("daemon-reload", check=False)
        if running:
            systemctl("start", SERVICE, check=False)
        raise


def configure(current, repository):
    print("Шаг 1/3. Создайте отдельного бота командой /newbot в @BotFather.")
    token = getpass.getpass("Вставьте токен" + (" [Enter — сохранить]: " if current else ": ")).strip()
    if not token and current:
        token = current["token"]
    bot = Telegram(token)
    username = bot.call("getMe")["username"]
    if bot.call("getWebhookInfo")["url"]:
        raise BotError("У бота настроен webhook. Используйте отдельного бота для VPS Manager.")
    if current and token == current["token"]:
        print(f"Шаг 2/3. Используется ранее привязанный личный чат @{username}.")
        chat_id = current["chat_id"]
    else:
        chat_id = pair(bot, username)
    print("Шаг 3/3. Настройте уведомления.")
    config = {**(current or {}), "token": token, "chat_id": chat_id}
    notification_settings(config)
    apply_config(config, repository)
    print(f"Бот @{username} подключён. Отправьте /status в личном чате.")


def manage(action, repository=None):
    if not shutil.which("systemctl") or not Path("/run/systemd/system").is_dir():
        raise BotError("Для Telegram-бота требуется запущенный systemd.")
    if action == "setup":
        version = subprocess.check_output(["systemctl", "--version"], text=True).split()[1]
        if int(version) < 247:
            raise BotError("Для Telegram-бота требуется systemd 247 или новее.")
    DIRECTORY.mkdir(mode=0o755, exist_ok=True)
    with (DIRECTORY / "lock").open("a") as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            raise BotError("Настройка Telegram уже открыта в другом сеансе.") from None
        current = json.loads(CONFIG.read_text()) if CONFIG.exists() else None
        if action == "setup":
            configure(current, repository)
            return
        if action == "remove":
            if UNIT.exists():
                systemctl("disable", "--now", SERVICE)
                if Path("/var/lib/private/vps-manager-telegram").is_dir():
                    systemctl("clean", "--what=state", SERVICE)
                UNIT.unlink()
                systemctl("daemon-reload")
            CONFIG.unlink(missing_ok=True)
            (DIRECTORY / "bot.py").unlink(missing_ok=True)
            print("Telegram-бот отключён. Токен и привязка удалены с сервера.")
            return
        if not current:
            raise BotError("Сначала подключите бота через мастер.")
        if action == "notifications":
            notification_settings(current)
            apply_config(current, repository)
            print("Настройки уведомлений сохранены.")
        elif action == "test":
            Telegram(current["token"]).send(current["chat_id"], "VPS Manager — тестовое уведомление\n" + server_status())
            print("Тестовое уведомление отправлено.")
        elif action == "status":
            systemctl("status", "--no-pager", SERVICE, check=False)


if __name__ == "__main__":
    try:
        action = sys.argv[1]
        if action == "run":
            run_bot()
        else:
            manage(action, *sys.argv[2:])
    except (KeyboardInterrupt, EOFError):
        sys.exit("\nДействие отменено.")
    except BotError as error:
        sys.exit(str(error))
    except (OSError, ValueError, subprocess.CalledProcessError):
        sys.exit("Операция не выполнена. Проверьте состояние службы и системный журнал.")
