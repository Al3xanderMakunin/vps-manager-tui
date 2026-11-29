package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

const installedBashManager = "/opt/vps-manager/vps-manager.sh"

type scenario struct {
	key         string
	title       string
	description string
}

func (s scenario) Title() string       { return s.title }
func (s scenario) Description() string { return s.description }
func (s scenario) FilterValue() string { return s.title }

func scenarioMenu(delegate list.DefaultDelegate, lang language) list.Model {
	menu := list.New([]list.Item{
		scenario{"0", "Skynet", lang.text("Управление группой серверов", "Manage a group of servers")},
		scenario{"1", lang.text("Безопасность", "Security"), lang.text("SSH, firewall, Fail2Ban и настройки ядра", "SSH, firewall, Fail2Ban and kernel settings")},
		scenario{"2", lang.text("Шейпер трафика", "Traffic shaper"), lang.text("Ограничение скорости на базе eBPF", "eBPF bandwidth limits")},
		scenario{"3", "TLS Reality Scanner", lang.text("Подбор SNI", "Find an SNI hostname")},
		scenario{"4", lang.text("Сервисное меню", "Maintenance"), lang.text("Обновление системы, сеть и замеры", "System updates, networking and benchmarks")},
		scenario{"5", lang.text("Диагностика и журналы", "Diagnostics and logs"), lang.text("Журнал VPS Manager", "VPS Manager log")},
		scenario{"6", lang.text("Очистка системы", "System cleanup"), lang.text("Docker, APT, журналы и анализ диска", "Docker, APT, logs and disk analysis")},
		scenario{"7", lang.text("Мои Bash-скрипты", "My Bash scripts"), lang.text("Управление сохранёнными скриптами", "Manage saved scripts")},
		scenario{"9", lang.text("Автообновление сервисов", "Automatic service updates"), lang.text("Настройки и запуск обновлений", "Configure and run updates")},
		scenario{"g", "VPN Gateway", lang.text("Мастер настройки шлюза", "Gateway setup wizard")},
		scenario{"t", lang.text("Telegram-бот", "Telegram bot"), lang.text("Настройка службы и уведомлений", "Configure the service and notifications")},
		scenario{"w", lang.text("Виджеты", "Widgets"), lang.text("Настройка главной панели Bash", "Configure the Bash dashboard")},
		scenario{"m", lang.text("Критические обновления", "Critical updates"), lang.text("Мастер применения миграций", "Run the migration wizard")},
		scenario{"d", lang.text("Удалить VPS Manager Bash", "Uninstall VPS Manager Bash"), lang.text("Открыть мастер удаления", "Open the uninstall wizard")},
		scenario{"s", lang.text("Поддержка проекта", "Support the project"), lang.text("Ссылки и способы поддержать разработчика", "Links and ways to support the developer")},
		scenario{"", lang.text("Панель VPS Manager Bash", "VPS Manager Bash dashboard"), lang.text("Состояние системы и обновление VPS Manager Bash", "System status and VPS Manager Bash updates")},
	}, delegate, 60, 16)
	menu.Title = lang.text("Локальные сценарии VPS Manager", "Local VPS Manager workflows")
	menu.SetFilteringEnabled(false)
	menu.SetShowHelp(false)
	return menu
}

type scenarioResult struct{ err error }

func scenarioCommand(manager, key string, lang language) (*exec.Cmd, error) {
	if runtime.GOOS != "linux" {
		return nil, errors.New(lang.text("локальные сценарии доступны на Linux", "local workflows are available on Linux"))
	}
	useSudo := manager == "" && os.Geteuid() != 0
	if manager == "" {
		manager = installedBashManager
	}
	path, err := filepath.Abs(manager)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf(lang.text("открытие Bash-версии: %w", "open Bash edition: %w"), err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New(lang.text("укажите путь к файлу vps-manager.sh", "specify the path to the vps-manager.sh file"))
	}

	args := []string{path}
	if key != "" {
		args = append(args, "--menu", key)
	}
	if useSudo {
		return exec.Command("sudo", append([]string{"--", "/bin/bash"}, args...)...), nil
	}
	return exec.Command("/bin/bash", args...), nil
}

func (m *model) runScenario(s scenario) tea.Cmd {
	if s.key == "4" {
		m.maintenance = &maintenanceView{}
		return nil
	}
	if s.key == "5" {
		m.log = &logView{
			path: m.logPath,
			lang: m.lang,
			viewport: viewport.New(
				viewport.WithWidth(max(1, m.width)),
				viewport.WithHeight(max(1, m.height-3)),
			),
		}
		m.log.viewport.SoftWrap = true
		return m.log.snapshot
	}
	return m.runBashScenario(s.key)
}

func (m *model) runBashScenario(key string) tea.Cmd {
	m.setScenarioStatus("")
	cmd, err := scenarioCommand(m.bashManager, key, m.lang)
	if err != nil {
		m.setScenarioStatus(err.Error())
		return nil
	}
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return scenarioResult{err: err}
	})
}

func (m *model) setScenarioStatus(status string) {
	if m.maintenance != nil {
		m.maintenance.status = status
		return
	}
	m.scenarioStatus = status
}
