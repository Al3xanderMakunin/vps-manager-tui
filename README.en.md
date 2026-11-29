<p align="right">
  <a href="README.md"><img src="https://cdn.jsdelivr.net/gh/hampusborgos/country-flags@main/svg/ru.svg" alt="RU" width="20" /> RU</a> |
  <a href="README.en.md"><img src="https://cdn.jsdelivr.net/gh/hampusborgos/country-flags@main/svg/us.svg" alt="EN" width="20" /> EN</a>
</p>

<a id="en"></a>

# VPS Manager 🚀

**VPS Manager** is a terminal UI for managing one or more Linux servers.

---

### ✨ KEY FEATURES

#### 🌐 Centralized server management with Skynet

- Add and remove servers, connect over SSH using managed keys, and run commands on selected servers.
- Install VPS Manager automatically on remote servers.
- Run commands for diagnostics, security, and system maintenance.

#### 🚦 Traffic shaping

- Set an individual transfer rate limit for each user, such as 10 Mbps.
- Configure the port and rate limits through the menu.

#### 🎛️ Dashboard

- View CPU, memory, and disk usage.
- Run Ookla Speedtest and estimate how many users a node can support.
- View kernel version, virtualization type, network latency, and Remnawave status.
- Configure widgets and data refresh intervals.

#### 🛡️ Security

- Configure UFW firewall rules with profiles for common services.
- Block IP addresses automatically with Fail2Ban based on SSH logs.
- Apply kernel security settings through sysctl.
- Back up and restore security configurations.

#### 💿 Remnawave management

- Install the control panel and nodes separately or together.
- Install nodes on remote servers through Skynet.
- View logs and restart components.

#### 🐳 Docker management

- Remove unused images, networks, volumes, and stopped containers after confirmation.
- View logs and statistics, and start, stop, or restart containers.

---

### 🗺️ ROADMAP

Planned features

- **[ ] 💿 Remnawave Panel:** Installation, configuration, and management.
- **[ ] 🤖 VPS Manager Telegram bot:** Installation and configuration.
- **[ ] 🚀 Full Telegram Integration:**
  - Manage servers and your fleet via commands in a Telegram bot.
  - Receive notifications about critical events (high load, Fail2Ban attacks, low disk space).
  - Request the status of any server in the fleet with a single command.
- **[ ] 🌐 Web Interface (Long-Term Goal):**
  - A lightweight web panel for visually monitoring the Skynet fleet.
- **[ ] 🔔 Advanced Monitoring and Alerting:**
  - Configure thresholds for CPU, RAM, and disk usage to automatically send notifications.
- **[ ] 🛡️ Enhanced Security Scenarios:**
  - Automated incident response (e.g., blocking IPs that initiate scanning attempts).

---

## 📥 INSTALLATION

Run the following command to install the stable version.

### Stable branch (main):
```bash
wget -O install.sh https://raw.githubusercontent.com/Al3xanderMakunin/vps-manager-tui/main/install.sh \
  && bash install.sh \
  && vps-manager
```

For existing installations, see the [migration notes](docs/MIGRATIONS.md#переход-на-vps-manager).

---

## 🚀 HOW TO RUN

Run the following command in a terminal.
```bash
sudo vps-manager
```
**Remove files from a failed installation**
```bash
rm -f /usr/local/bin/vps-manager && rm -rf /opt/vps-manager && rm -f install.sh
```

---

## 🧩 DEVELOPER DOCUMENTATION

These documents describe the menu manifest architecture and how to extend VPS Manager.

- **`docs/STYLE_GUIDE.md`** — Coding standards, interface conventions, and use of shared functions.
- `docs/GUIDE_MODULES.md` – How to write new modules and integrate them into the menu.
- `WARP.md` — The development journal and a high-level architecture overview.
- `docs/GUIDE_SKYNET_WIDGETS.md` – How to build your own widgets and Skynet commands.

Before making changes, review **`docs/STYLE_GUIDE.md`**.

---

## Support the project

### Cryptocurrency:
- **USDT (TRC20):** `TKPnnmtJcDM7B2uCoLQciwZmS7f8ckMNx9` 💎
- **Bitcoin (BTC):** `bc1q235adg3dd4t43jmkpqka0hj305la43md38fc0n` ₿

[💰 Donate via Telegram](https://t.me/tribute/app?startapp=dxrn)
