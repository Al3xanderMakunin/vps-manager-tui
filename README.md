<p align="right">
  <a href="README.md"><img src="https://cdn.jsdelivr.net/gh/hampusborgos/country-flags@main/svg/ru.svg" alt="RU" width="20" /> RU</a> |
  <a href="README.en.md"><img src="https://cdn.jsdelivr.net/gh/hampusborgos/country-flags@main/svg/us.svg" alt="EN" width="20" /> EN</a>
</p>

<a id="ru"></a>

# VPS Manager

VPS Manager — терминальный интерфейс для работы с Linux-серверами. Приложение работает на Linux и macOS.

## Установка

Установщик скачивает готовый бинарник для x86-64 или ARM64, проверяет SHA-256 и запускает приложение. Нужны `sh`, `curl`, `tar` и `sha256sum` или `shasum`. Установка выполняется в домашний каталог.

```sh
curl -fsSLo install-go.sh https://raw.githubusercontent.com/Al3xanderMakunin/vps-manager-tui/main/install-go.sh && sh install-go.sh
```

Для повторного запуска используйте `~/.local/bin/vps-manager-tui`. Чтобы установить конкретный релиз, передайте его тег через `VPS_MANAGER_GO_RELEASE`.

## Использование

- При запуске выберите русский или английский. Флаги `--lang ru` и `--lang en` пропускают выбор языка.
- В списке серверов нажмите `a` для добавления, `e` для редактирования, `d` для удаления записи с подтверждением или `/` для поиска. Клавиша `Enter` выполняет `uptime` на выбранном сервере по SSH. Укажите приватный ключ без парольной фразы и заранее добавьте доверенный ключ хоста в `~/.ssh/known_hosts`. При удалении записи файл ключа остаётся на диске.
- Нажмите `m` для локальных сценариев. «Журнал» обновляет содержимое файла раз в секунду. По умолчанию читается `/var/log/vps-manager.log`. Другой доступный для чтения файл можно указать через `--log-file`.
- В «Сервисном меню» можно обновить локальную систему через APT на Debian или Ubuntu. Приложение запрашивает подтверждение перед запуском APT, которому требуются права root или `sudo`.
- По умолчанию список серверов хранится в `vps-manager-tui/servers.json` внутри пользовательского каталога конфигурации (`$XDG_CONFIG_HOME` или `~/.config` на Linux, `~/Library/Application Support` на macOS). Флаг `--config` задаёт другой JSON-файл. Флаг `--nerd-icons` включает иконку для Nerd Font.

## Переход с Bash-версии

Проект перешёл на Go. Порядок переноса списка серверов и состояние прежних функций описаны в [руководстве по переходу](docs/MIGRATIONS.md).

## Разработка

Требуется Go 1.26 или новее.

```sh
go run ./cmd/vps-manager-tui
go test ./...
```
