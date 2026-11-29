package main

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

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
		scenario{"maintenance", lang.text("Сервисное меню", "Maintenance"), lang.text("Обновление через APT, установка MOTD и Beszel Agent", "APT updates, MOTD and Beszel Agent installation")},
		scenario{"memory", lang.text("ОЗУ и swap", "RAM and swap"), lang.text("Состояние памяти на локальном Linux", "View memory status on the local Linux system")},
		scenario{"disk", lang.text("Анализатор диска", "Disk analyzer"), lang.text("Крупные файлы и каталоги на локальном Linux", "Find large files and directories on local Linux")},
		scenario{"logs", lang.text("Журнал", "Logs"), lang.text("Просмотр журнала VPS Manager", "View the VPS Manager log")},
	}, delegate, 60, 16)
	menu.Title = lang.text("Локальные сценарии VPS Manager", "Local VPS Manager workflows")
	menu.SetFilteringEnabled(false)
	menu.SetShowHelp(false)
	return menu
}

func (m *model) runScenario(s scenario) tea.Cmd {
	switch s.key {
	case "maintenance":
		m.maintenance = &maintenanceView{}
		return nil
	case "memory":
		m.openMemory()
		return nil
	case "disk":
		m.openDisk()
		return nil
	case "logs":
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
	return nil
}
