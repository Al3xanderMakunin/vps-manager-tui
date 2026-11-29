package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

type beszelConfig struct {
	key, hubURL, token string
}

type beszelInstallResult struct{ err error }

func (m *model) beszelForm() tea.Cmd {
	config := &beszelConfig{}
	m.beszel = config
	m.form = huh.NewForm(
		huh.NewGroup(huh.NewInput().
			Title(m.lang.text("Публичный ключ Beszel", "Beszel public key")).
			Value(&config.key).Validate(m.required)),
		huh.NewGroup(huh.NewInput().
			Title(m.lang.text("Ссылка на Beszel Hub", "Beszel Hub URL")).
			Value(&config.hubURL).Validate(func(value string) error {
			hub, err := url.Parse(strings.TrimSpace(value))
			if err != nil || hub.Hostname() == "" || (hub.Scheme != "http" && hub.Scheme != "https") {
				return errors.New(m.lang.text("Введите полный URL с http:// или https://", "Enter a full URL with http:// or https://"))
			}
			return nil
		})),
		huh.NewGroup(huh.NewInput().
			Title(m.lang.text("Токен Beszel Agent", "Beszel Agent token")).
			EchoMode(huh.EchoModePassword).Value(&config.token).Validate(m.required)),
	).WithTheme(huh.ThemeFunc(huh.ThemeCatppuccin))
	return m.form.Init()
}

func (c beszelConfig) compose() string {
	quote := func(value string) string {
		// Compose expands dollar signs even inside quoted YAML strings.
		encoded, _ := json.Marshal(strings.ReplaceAll(strings.TrimSpace(value), "$", "$$"))
		return string(encoded)
	}
	return fmt.Sprintf(`services:
  beszel-agent:
    image: henrygd/beszel-agent
    container_name: beszel-agent
    restart: unless-stopped
    network_mode: host
    volumes:
      - ./beszel_agent_data:/var/lib/beszel-agent
      - /var/run/docker.sock:/var/run/docker.sock:ro
      # - /mnt/disk1/.beszel:/extra-filesystems/disk1:ro
    environment:
      LISTEN: "45876"
      KEY: %s
      HUB_URL: %s
      TOKEN: %s
`, quote(c.key), quote(c.hubURL), quote(c.token))
}

const beszelInstallScript = `
set -eu
config=$(cat)

if ! command -v docker >/dev/null || ! docker compose version >/dev/null 2>&1; then
    if ! command -v apt-get >/dev/null; then
        echo "Installing Docker and Docker Compose requires apt-get." >&2
        exit 1
    fi
    export DEBIAN_FRONTEND=noninteractive
    apt-get -o APT::Update::Error-Mode=any update
    if ! command -v docker >/dev/null; then
        apt-get install -y docker.io
    fi
    if ! docker compose version >/dev/null 2>&1; then
        for package in docker-compose-v2 docker-compose-plugin docker-compose; do
            if apt-cache show "$package" >/dev/null 2>&1; then
                apt-get install -y "$package"
                if docker compose version >/dev/null 2>&1; then
                    break
                fi
            fi
        done
    fi
fi
docker compose version

socket=unix:///var/run/docker.sock
if ! docker --host "$socket" info >/dev/null 2>&1; then
    systemctl start docker
fi
docker --host "$socket" info >/dev/null

umask 077
directory=/opt/beszel-agent
mkdir -p -- "$directory"
temporary=$(mktemp "$directory/.compose.XXXXXX")
trap 'rm -f -- "$temporary"' EXIT
printf '%s\n' "$config" > "$temporary"
mv -fT -- "$temporary" "$directory/compose.yaml"
cd "$directory"
docker --host "$socket" compose -f compose.yaml up -d --wait
`

func runBeszelInstall(config beszelConfig, lang language) tea.Cmd {
	if runtime.GOOS != "linux" {
		return func() tea.Msg {
			return beszelInstallResult{errors.New(lang.text("установка Beszel Agent доступна на Linux", "Beszel Agent installation is available on Linux"))}
		}
	}

	cmd := exec.Command("/bin/bash", "-c", beszelInstallScript)
	if os.Geteuid() != 0 {
		cmd = exec.Command("/usr/bin/sudo", "--", "/bin/bash", "-c", beszelInstallScript)
	}
	cmd.Stdin = strings.NewReader(config.compose())
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return beszelInstallResult{err: err} })
}
