<p align="right">
  <a href="README.md"><img src="https://cdn.jsdelivr.net/gh/hampusborgos/country-flags@main/svg/ru.svg" alt="RU" width="20" /> RU</a> |
  <a href="README.en.md"><img src="https://cdn.jsdelivr.net/gh/hampusborgos/country-flags@main/svg/us.svg" alt="EN" width="20" /> EN</a>
</p>

<a id="ru"></a>

# VPS Manager 🚀

**VPS Manager** — TUI для управления одним или несколькими Linux-серверами.

---

<details>
  <summary><b>✨ КЛЮЧЕВЫЕ ВОЗМОЖНОСТИ</b></summary>

#### 🌐 Централизованное управление серверами через Skynet

- Добавление и удаление серверов, подключение по SSH с управлением ключами и выполнение команд на выбранных серверах.
- Автоматическая установка VPS Manager на удалённые серверы.
- Команды для диагностики, настройки безопасности и обслуживания системы.

#### 🚦 Ограничение скорости передачи данных

- Индивидуальный лимит скорости для каждого пользователя, например 10 Мбит/с.
- Настройка порта и ограничений через меню.

#### 🎛️ Панель состояния

- Показатели загрузки процессора, оперативной памяти и диска.
- Тест скорости Ookla Speedtest и оценка числа пользователей, которое может обслуживать узел.
- Сведения о версии ядра, виртуализации, сетевой задержке и состоянии Remnawave.
- Настройка виджетов и частоты обновления данных.

#### 🛡️ Безопасность

- Настройка межсетевого экрана UFW с готовыми профилями для стандартных служб.
- Автоматическая блокировка IP-адресов в Fail2Ban по данным журналов SSH.
- Усиление защиты ядра с помощью sysctl.
- Создание и восстановление резервных копий настроек безопасности.

#### 💿 Управление Remnawave

- Установка панели управления и узлов Remnawave отдельно или совместно.
- Установка узлов на удалённые серверы через Skynet.
- Просмотр журналов и перезапуск компонентов.

#### 🐳 Управление Docker

- Очистка неиспользуемых образов, сетей, томов и остановленных контейнеров после подтверждения.
- Просмотр журналов и статистики, запуск, остановка и перезапуск контейнеров.

</details>

---

<details>
  <summary><b>🗺️ ДОРОЖНАЯ КАРТА (ROADMAP)</b></summary>

  <br>

Запланированные возможности

- **[ ] 💿 Панель Remnawave:** Установка, настройка и управление.
- **[ ] 🤖 Бот Telegram "VPS Manager":** Установка и настройка.
- **[ ] 🚀 Полноценная интеграция с Telegram:**
  - Управление серверами и группами серверов через команды в Telegram-боте.
  - Получение уведомлений о критических событиях (высокая нагрузка, атаки Fail2Ban, нехватка места на диске).
  - Запрос статуса любого зарегистрированного сервера одной командой.
- **[ ] 🌐 Веб-интерфейс (в далекой перспективе):**
  - Легковесная веб-панель для визуального мониторинга серверов Skynet.
- **[ ] 🔔 Продвинутый мониторинг и уведомления:**
  - Настройка пороговых значений для CPU, RAM, диска и автоматическая отправка уведомлений.
- **[ ] 🛡️ Расширенные сценарии безопасности:**
  - Автоматическое реагирование на инциденты (например, блокировка IP-адресов, с которых идут попытки сканирования).

</details>

---

<details>
  <summary><b>📥 УСТАНОВКА</b></summary>

  <br>
  
Выполните команду для выбранной ветки.

  <br>
  
### Стабильная ветка (main)

```bash
wget -O install.sh https://raw.githubusercontent.com/Al3xanderMakunin/vps-manager-tui/main/install.sh \
  && bash install.sh \
  && vps-manager
```

При переходе с предыдущей установки см. [перенос настроек](docs/MIGRATIONS.md#переход-на-vps-manager).

### Восстановление команды vps-manager

```bash
# 1. Удалить псевдоним из текущего сеанса
unalias vps-manager 2>/dev/null

# 2. Убрать из .bashrc
sed -i "/alias vps-manager=/d" /root/.bashrc

# 3. Создать сценарий запуска вручную
cat > /usr/local/bin/vps-manager << 'EOF'
#!/bin/bash
TARGET="/opt/vps-manager/vps-manager.sh"
if [[ $EUID -eq 0 ]]; then
    exec "$TARGET" "$@"
elif command -v sudo >/dev/null 2>&1; then
    exec sudo "$TARGET" "$@"
else
    exec "$TARGET" "$@"
fi
EOF
chmod +x /usr/local/bin/vps-manager

# 4. Запуск
vps-manager
```

</details>

---

<details>
  <summary><b>🚀 КАК ЗАПУСТИТЬ?</b></summary>

  <br>
  
Выполните команду в терминале.

```bash
sudo vps-manager
```

**или**

```bash
vps-manager
```

**Удаление файлов после неудачной установки**

```bash
rm -f /usr/local/bin/vps-manager && rm -rf /opt/vps-manager && rm -f install.sh
```

</details>

---

<details>
  <summary><b>🧩 ДОКУМЕНТАЦИЯ ДЛЯ РАЗРАБОТЧИКОВ</b></summary>

  <br>
  
Документы описывают архитектуру манифестов меню и порядок расширения VPS Manager.

- **`docs/STYLE_GUIDE.md`** — Единый стандарт оформления кода, UI и использования вспомогательных функций.
- `docs/GUIDE_MODULES.md` — Как правильно писать новые модули и встраивать их в меню.
- `WARP.md` — Журнал разработки и высокоуровневый обзор архитектуры.
- `docs/GUIDE_SKYNET_WIDGETS.md` — Создание виджетов и команд Skynet.

Перед внесением изменений изучите **`docs/STYLE_GUIDE.md`**.

</details>

---

## Поддержать проект

### Криптовалюта

- **USDT (TRC20):** `TKPnnmtJcDM7B2uCoLQciwZmS7f8ckMNx9` 💎
- **Bitcoin (BTC):** `bc1q235adg3dd4t43jmkpqka0hj305la43md38fc0n` ₿

[💰 Пожертвование через Telegram](https://t.me/tribute/app?startapp=dxrn)

  <br>
  
<details>
  <summary><b>🌟 История звёзд на GitHub</b></summary>
  
[![Star History Chart](https://api.star-history.com/svg?repos=Al3xanderMakunin/vps-manager-tui&type=Date)](https://star-history.com/#Al3xanderMakunin/vps-manager-tui&Date)

</details>
