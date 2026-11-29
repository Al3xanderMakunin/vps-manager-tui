<p align="right">
  <a href="README.md"><img src="https://cdn.jsdelivr.net/gh/hampusborgos/country-flags@main/svg/ru.svg" alt="RU" width="20" /> RU</a> |
  <a href="README.en.md"><img src="https://cdn.jsdelivr.net/gh/hampusborgos/country-flags@main/svg/us.svg" alt="EN" width="20" /> EN</a>
</p>

<a id="en"></a>

# VPS Manager

VPS Manager is a terminal interface for working with Linux servers. The application runs on Linux and macOS.

## Installation

The installer downloads the x86-64 or ARM64 binary, verifies its SHA-256 checksum, and launches the application. It uses `sh`, `curl`, `tar`, and either `sha256sum` or `shasum`. It installs into your home directory.

```sh
curl -fsSLo install-go.sh https://raw.githubusercontent.com/Al3xanderMakunin/vps-manager-tui/main/install-go.sh && sh install-go.sh
```

Run `~/.local/bin/vps-manager-tui` to open the application again. Set `VPS_MANAGER_GO_RELEASE` to a release tag to install that version.

## Usage

- Choose Russian or English at startup. Use `--lang ru` or `--lang en` to skip the picker.
- In the server list, press `a` to add, `e` to edit, `d` to delete an entry after confirmation, or `/` to search. Press `Enter` to run `uptime` over SSH on the selected host. Supply a private key without a passphrase and add the trusted host key to `~/.ssh/known_hosts` first. Deleting an entry leaves its key file on disk.
- Press `x` on a selected server, then `1` to check disk usage and large directories under `/var`, or `2` to view load, top CPU processes, IPv4 addresses, and routes. Diagnostics run as the configured SSH user and can inspect the directories that user can access.
- Press `m` for local workflows. Logs refreshes the selected file once a second. It reads `/var/log/vps-manager.log` by default. Use `--log-file` to select another readable file.
- In local workflows, RAM and swap shows memory usage, cache, and active swap on Linux. Press `r` to refresh.
- Disk analyzer shows the ten largest immediate files and subdirectories under `/var/log`, `/var/lib/docker`, `/var/cache/apt`, or `/tmp`. It scans the local Linux system with the current user’s permissions. Press the number next to a subdirectory to open it, and `Esc` to go back.
- Maintenance runs an APT update on the local Debian or Ubuntu system. The application prompts for confirmation before starting APT, which requires root or `sudo`. After confirmation, Clear the APT cache removes downloaded package archives.
- Clean up archived system journals runs `journalctl` with 3-day and 100 MiB limits after confirmation. It requires root or `sudo` on Linux.
- The server list lives in `vps-manager-tui/servers.json` under the user configuration directory (`$XDG_CONFIG_HOME` or `~/.config` on Linux, `~/Library/Application Support` on macOS). Use `--config` to select a different JSON file or `--nerd-icons` to show a Nerd Font icon.

## Moving from the Bash edition

The project has moved to Go. The Bash fleet database can be transferred manually by adding entries to the Go server list. The [migration guide](docs/MIGRATIONS.md) describes the field mapping and lists the workflows still awaiting a Go implementation.

## Development

Go 1.26 or later is required.

```sh
go run ./cmd/vps-manager-tui
go test ./...
```
