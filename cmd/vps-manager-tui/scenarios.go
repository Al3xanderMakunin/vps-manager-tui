package main

import (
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

func scenarioMenu(delegate list.DefaultDelegate) list.Model {
	menu := list.New([]list.Item{
		scenario{"0", "Skynet", "Управление группой серверов"},
		scenario{"1", "Безопасность", "SSH, firewall, Fail2Ban и настройки ядра"},
		scenario{"2", "Шейпер трафика", "Ограничение скорости на базе eBPF"},
		scenario{"3", "TLS Reality Scanner", "Подбор SNI"},
		scenario{"4", "Сервисное меню", "Обновление системы, сеть и замеры"},
		scenario{"5", "Диагностика и журналы", "Журнал VPS Manager"},
		scenario{"6", "Очистка системы", "Docker, APT, журналы и анализ диска"},
		scenario{"7", "Мои Bash-скрипты", "Управление сохранёнными скриптами"},
		scenario{"9", "Автообновление сервисов", "Настройки и запуск обновлений"},
		scenario{"g", "VPN Gateway", "Мастер настройки шлюза"},
		scenario{"t", "Telegram-бот", "Настройка службы и уведомлений"},
		scenario{"w", "Виджеты", "Настройка главной панели Bash"},
		scenario{"m", "Критические обновления", "Мастер применения миграций"},
		scenario{"d", "Удалить VPS Manager Bash", "Открыть мастер удаления"},
		scenario{"s", "Поддержка проекта", "Ссылки и способы поддержать разработчика"},
		scenario{"", "Панель VPS Manager Bash", "Состояние системы и обновление VPS Manager Bash"},
	}, delegate, 60, 16)
	menu.Title = "Локальные сценарии VPS Manager"
	menu.SetFilteringEnabled(false)
	menu.SetShowHelp(false)
	return menu
}

type scenarioResult struct{ err error }

func scenarioCommand(manager, key string) (*exec.Cmd, error) {
	if runtime.GOOS != "linux" {
		return nil, fmt.Errorf("локальные сценарии доступны на Linux")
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
		return nil, fmt.Errorf("открытие Bash-версии: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("укажите путь к файлу vps-manager.sh")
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
	cmd, err := scenarioCommand(m.bashManager, key)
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
