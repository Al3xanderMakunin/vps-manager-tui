<p align="right">
  <a href="README.md"><img src="https://cdn.jsdelivr.net/gh/hampusborgos/country-flags@main/svg/ru.svg" alt="RU" width="20" /> RU</a> |
  <a href="README.en.md"><img src="https://cdn.jsdelivr.net/gh/hampusborgos/country-flags@main/svg/us.svg" alt="EN" width="20" /> EN</a>
</p>

<a id="en"></a>

# VPS Manager 🚀

**VPS Manager** is a terminal UI for managing one or more Linux servers.

## Go edition

Choose **Русский** or **English** at startup. Use `--lang ru` or `--lang en` to skip the picker. The choice applies to the Go interface. Workflows opened in Bash display their own interface.

The installer downloads the Go edition from the latest GitHub release, verifies its checksum, and launches it on Linux and macOS (x86-64 and ARM64). Set `VPS_MANAGER_GO_RELEASE` to a release tag to install that version.

```bash
curl -fsSLo install-go.sh https://raw.githubusercontent.com/Al3xanderMakunin/vps-manager-tui/main/install-go.sh && bash install-go.sh
```

Run `~/.local/bin/vps-manager-tui` to open it again.

Press `m` to open the local workflows menu. The diagnostics and logs entry shows the log directly in Go and refreshes it every second. It reads `/var/log/vps-manager.log` by default. Use `--log-file` to select another file the current user can read.

In the maintenance menu, the APT system update runs `apt-get` directly from Go on Debian and Ubuntu. APT displays its output and prompts for package changes. The menu also opens the Bash workflows for archived repositories, network settings, benchmarks, and the dashboard profile.

The remaining sections open in Bash on the current Linux host and return to Go when they exit. They use the Bash configuration, including Skynet's separate server list. The Bash dashboard shows system status and provides access to Bash updates.

The default path is `/opt/vps-manager/vps-manager.sh`, launched with `sudo` when root privileges are needed. Opening individual sections requires a Bash version with `--menu` support. Use `--bash-manager /path/to/vps-manager.sh` to run a different copy with the current process privileges. The SSH server list and the log viewer are also available on macOS.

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
- View kernel version, virtualization type, and network latency.
- Configure widgets and data refresh intervals.

#### 🛡️ Security

- Configure UFW firewall rules with profiles for common services.
- Block IP addresses automatically with Fail2Ban based on SSH logs.
- Apply kernel security settings through sysctl.
- Back up and restore security configurations.

#### 🐳 Docker management

- Remove unused images, networks, volumes, and stopped containers after confirmation.
- View logs and statistics, and start, stop, or restart containers.

#### 🤖 Telegram bot

1. Create a dedicated bot with `/newbot` in @BotFather and copy its token.
2. Press `t` in the VPS Manager main menu and select the first option. Enter the token in the hidden prompt and send the displayed `/start <code>` command to the bot in a private chat.
3. Set RAM and root filesystem usage thresholds from 1 to 100%. Enter `0` to disable the corresponding alert. Use the Telegram menu to change thresholds or send a test message.

Send `/status` from the linked chat to see the local server's uptime, load averages, memory usage, and root filesystem usage. The bot checks thresholds about once a minute and sends alerts when usage crosses a threshold in either direction. The background service requires Python 3.8+, systemd 247+, and outbound HTTPS access to Telegram.

Release notifications are enabled by default and can be turned off in notification settings. The bot checks GitHub at startup and once an hour. If the latest release is newer than the installed version, the bot sends its version and link to the linked chat. If you connected the bot before this feature was added, save the notification settings once from the Telegram menu.

---

### 🗺️ ROADMAP

Planned features

- **[ ] 🚀 Full Telegram Integration:**
  - Manage servers and your fleet via commands in a Telegram bot.
  - Receive notifications about high CPU load and Fail2Ban events.
  - Request the status of any server in the fleet with a single command.
- **[ ] 🌐 Web Interface (Long-Term Goal):**
  - A lightweight web panel for visually monitoring the Skynet fleet.
- **[ ] 🔔 Advanced Monitoring and Alerting:**
  - Configure a CPU load threshold for automatic notifications.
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
