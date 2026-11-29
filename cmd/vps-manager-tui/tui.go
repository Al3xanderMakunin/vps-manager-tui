package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

func (s server) Title() string { return terminalText(s.Name) }
func (s server) Description() string {
	return terminalText(fmt.Sprintf("%s@%s:%s", s.User, s.Host, s.Port))
}
func (s server) FilterValue() string { return s.Name + " " + s.Host }

type uptimeResult struct {
	serverName string
	output     string
	err        error
}

type model struct {
	lang          language
	configPath    string
	servers       []server
	list          list.Model
	form          *huh.Form
	beszel        *beszelConfig
	draft         *server
	formIndex     int
	confirmed     bool
	status        string
	checking      bool
	scenarios     list.Model
	showScenarios bool
	logPath       string
	log           *logView
	maintenance   *maintenanceView
	diagnostics   *diagnosticsView
	memory        *viewport.Model
	disk          *diskView
	width, height int
}

func serverItems(servers []server) []list.Item {
	items := make([]list.Item, 0, len(servers))
	for _, s := range servers {
		items = append(items, s)
	}
	return items
}

func newModel(configPath string, servers []server, nerdIcons bool, lang language) *model {
	accent := lipgloss.Color("#cba6f7")
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(accent).BorderForeground(accent)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(lipgloss.Color("#cdd6f4")).BorderForeground(accent)
	menu := list.New(serverItems(servers), delegate, 60, 16)
	menu.Title = "VPS Manager"
	if nerdIcons {
		menu.Title = "\uf233  " + menu.Title
	}
	menu.Styles.Title = menu.Styles.Title.Background(accent).Foreground(lipgloss.Color("#1e1e2e"))
	menu.SetShowHelp(false)
	menu.FilterInput.Prompt = lang.text("Поиск: ", "Filter: ")
	scenarios := scenarioMenu(delegate, lang)
	scenarios.Styles.Title = menu.Styles.Title
	return &model{
		lang: lang, configPath: configPath, servers: servers, list: menu, scenarios: scenarios,
		logPath: defaultLogPath, width: 60, height: 21,
	}
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) required(value string) error {
	if strings.TrimSpace(value) == "" {
		return errors.New(m.lang.text("Заполните поле", "This field is required"))
	}
	return nil
}

func (m *model) serverForm(s server, index int) tea.Cmd {
	m.draft = &s
	m.formIndex = index
	m.form = huh.NewForm(huh.NewGroup(
		huh.NewInput().Title(m.lang.text("Название", "Name")).Value(&s.Name).Validate(m.required),
		huh.NewInput().Title(m.lang.text("Адрес (домен или IP)", "Address (hostname or IP)")).Value(&s.Host).Validate(m.required),
		huh.NewInput().Title(m.lang.text("Порт", "Port")).Value(&s.Port).Validate(func(value string) error { return validPort(value, m.lang) }),
		huh.NewInput().Title(m.lang.text("Пользователь SSH", "SSH user")).Value(&s.User).Validate(m.required),
		huh.NewInput().Title(m.lang.text("Путь к приватному ключу", "Private key path")).Value(&s.Key).Validate(m.required),
	)).WithTheme(huh.ThemeFunc(huh.ThemeCatppuccin))
	return m.form.Init()
}

func (m *model) deleteForm(s server, index int) tea.Cmd {
	m.formIndex = index
	m.confirmed = false
	m.form = huh.NewForm(huh.NewGroup(
		huh.NewConfirm().
			Title(fmt.Sprintf(m.lang.text("Удалить запись «%s» (%s)?", "Delete “%s” (%s)?"), s.Title(), s.Description())).
			Affirmative(m.lang.text("Удалить", "Delete")).Negative(m.lang.text("Отмена", "Cancel")).Value(&m.confirmed),
	)).WithTheme(huh.ThemeFunc(huh.ThemeCatppuccin))
	return m.form.Init()
}

func (m *model) saveForm() {
	if m.draft == nil && !m.confirmed {
		return
	}
	servers := slices.Clone(m.servers)
	var status string
	if m.draft == nil {
		servers = slices.Delete(servers, m.formIndex, m.formIndex+1)
		status = m.lang.text("Сервер удалён", "Server deleted")
	} else {
		s := *m.draft
		s.Name = strings.TrimSpace(s.Name)
		s.Host = strings.TrimSpace(s.Host)
		s.User = strings.TrimSpace(s.User)
		s.Key = strings.TrimSpace(s.Key)
		if m.formIndex == len(servers) {
			servers = append(servers, s)
			status = m.lang.text("Сервер добавлен", "Server added")
		} else {
			servers[m.formIndex] = s
			status = m.lang.text("Сервер изменён", "Server updated")
		}
	}
	if err := saveServers(m.configPath, servers); err != nil {
		m.status = fmt.Sprintf(m.lang.text("Не удалось сохранить список серверов — %v", "Could not save the server list — %v"), err)
		return
	}
	m.servers = servers
	m.status = status
	filter := m.list.FilterValue()
	m.list.ResetFilter()
	m.list.SetItems(serverItems(servers))
	if filter != "" {
		m.list.SetFilterText(filter)
	}
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.list.SetSize(msg.Width, max(4, msg.Height-5))
		m.scenarios.SetSize(msg.Width, max(4, msg.Height-5))
		if m.disk != nil {
			m.disk.viewport.SetWidth(max(1, msg.Width))
			m.disk.viewport.SetHeight(max(1, msg.Height-4))
		}
		if m.memory != nil {
			m.memory.SetWidth(max(1, msg.Width))
			m.memory.SetHeight(max(1, msg.Height-3))
		}
		if m.diagnostics != nil {
			m.diagnostics.viewport.SetWidth(max(1, msg.Width))
			m.diagnostics.viewport.SetHeight(max(1, msg.Height-3))
		}
		if m.log != nil {
			follow := m.log.viewport.AtBottom()
			m.log.viewport.SetWidth(max(1, msg.Width))
			m.log.viewport.SetHeight(max(1, msg.Height-3))
			if follow {
				m.log.viewport.GotoBottom()
			}
		}
	case diskResult:
		if m.disk != nil && m.disk.currentPage() == msg.page {
			m.disk.cancel = nil
			msg.page.report = msg.report
			msg.page.entries = msg.entries
			m.disk.showPage()
		}
		return m, nil
	case diagnosticsResult:
		if m.diagnostics == msg.view {
			m.diagnostics.showResult(msg, m.lang)
		}
		return m, nil
	case logSnapshot:
		if m.log == msg.view {
			return m, m.log.refresh(msg)
		}
		return m, nil
	case systemUpdateResult:
		if m.maintenance == nil {
			return m, nil
		}
		if msg.err != nil {
			m.maintenance.status = fmt.Sprintf(m.lang.text("Обновление остановлено — %v", "Update stopped — %v"), msg.err)
		} else {
			m.maintenance.status = m.lang.text("Обновление завершено", "Update complete")
		}
		return m, nil
	case journalCleanResult:
		if m.maintenance != nil {
			if msg.err != nil {
				m.maintenance.status = fmt.Sprintf(m.lang.text("Не удалось очистить архивы системного журнала — %v", "Could not clean up archived system journals — %v"), msg.err)
			} else {
				m.maintenance.status = m.lang.text("Очистка архивов системного журнала завершена", "Archived system journal cleanup complete")
			}
		}
		return m, nil
	case aptCacheCleanResult:
		if m.maintenance != nil {
			if msg.err != nil {
				m.maintenance.status = fmt.Sprintf(m.lang.text("Не удалось очистить кэш APT — %v", "Could not clear the APT cache — %v"), msg.err)
			} else {
				m.maintenance.status = m.lang.text("Кэш APT очищен", "APT cache cleared")
			}
		}
		return m, nil
	case dockerInstallResult:
		if m.maintenance == nil {
			return m, nil
		}
		if msg.err != nil {
			m.maintenance.status = fmt.Sprintf(m.lang.text("Не удалось установить Docker — %v", "Could not install Docker — %v"), msg.err)
		} else {
			m.maintenance.status = m.lang.text("Docker установлен", "Docker installed")
		}
		return m, nil
	case motdInstallResult:
		if m.maintenance == nil {
			return m, nil
		}
		if msg.err != nil {
			m.maintenance.status = fmt.Sprintf(m.lang.text("Не удалось установить MOTD — %v", "Could not install MOTD — %v"), msg.err)
		} else {
			m.maintenance.status = m.lang.text("MOTD установлен", "MOTD installed")
		}
		return m, nil
	case beszelInstallResult:
		if m.maintenance == nil {
			return m, nil
		}
		if msg.err != nil {
			m.maintenance.status = fmt.Sprintf(m.lang.text("Не удалось запустить Beszel Agent — %v", "Could not start Beszel Agent — %v"), msg.err)
		} else {
			m.maintenance.status = m.lang.text("Beszel Agent запущен в /opt/beszel-agent", "Beszel Agent started in /opt/beszel-agent")
		}
		return m, nil
	case list.FilterMatchesMsg:
		m.list, _ = m.list.Update(msg)
		return m, nil
	case uptimeResult:
		m.checking = false
		if msg.err != nil {
			m.status = fmt.Sprintf("%s — %v", msg.serverName, msg.err)
		} else {
			m.status = fmt.Sprintf("%s — %s", msg.serverName, msg.output)
		}
	case tea.KeyPressMsg:
		if m.log != nil && (msg.String() == "esc" || msg.String() == "ctrl+c") {
			m.log = nil
			return m, nil
		}
		if msg.String() == "ctrl+c" {
			if m.disk != nil && m.disk.cancel != nil {
				m.disk.cancel()
			}
			return m, tea.Quit
		}
		if m.disk != nil {
			return m, m.updateDisk(msg)
		}
		if m.memory != nil {
			switch msg.String() {
			case "esc":
				m.memory = nil
			case "r":
				m.refreshMemory()
			default:
				next, cmd := m.memory.Update(msg)
				*m.memory = next
				return m, cmd
			}
			return m, nil
		}
		if m.diagnostics != nil {
			return m, m.updateDiagnostics(msg)
		}
		if m.maintenance != nil && m.form == nil {
			return m, m.updateMaintenance(msg.String())
		}
		if msg.String() == "esc" && m.form != nil {
			m.form, m.draft, m.beszel = nil, nil, nil
			return m, nil
		}
	}

	if m.log != nil {
		var cmd tea.Cmd
		m.log.viewport, cmd = m.log.viewport.Update(msg)
		return m, cmd
	}

	if m.form != nil {
		next, cmd := m.form.Update(msg)
		m.form = next.(*huh.Form)
		switch m.form.State {
		case huh.StateCompleted:
			if m.beszel != nil {
				install := runBeszelInstall(*m.beszel, m.lang)
				m.form, m.beszel = nil, nil
				return m, install
			}
			m.saveForm()
			m.form, m.draft, m.beszel = nil, nil, nil
		case huh.StateAborted:
			m.form, m.draft, m.beszel = nil, nil, nil
		}
		return m, cmd
	}

	if m.showScenarios {
		if key, ok := msg.(tea.KeyPressMsg); ok {
			switch key.String() {
			case "esc":
				m.showScenarios = false
				return m, nil
			case "enter":
				if selected, ok := m.scenarios.SelectedItem().(scenario); ok {
					return m, m.runScenario(selected)
				}
			}
		}
		var cmd tea.Cmd
		m.scenarios, cmd = m.scenarios.Update(msg)
		return m, cmd
	}

	if key, ok := msg.(tea.KeyPressMsg); ok && m.list.FilterState() != list.Filtering {
		switch key.String() {
		case "m":
			m.showScenarios = true
			return m, nil
		case "a":
			return m, m.serverForm(server{Port: "22"}, len(m.servers))
		case "e":
			if s, ok := m.list.SelectedItem().(server); ok {
				return m, m.serverForm(s, m.list.GlobalIndex())
			}
		case "d":
			if s, ok := m.list.SelectedItem().(server); ok {
				return m, m.deleteForm(s, m.list.GlobalIndex())
			}
		case "x":
			if s, ok := m.list.SelectedItem().(server); ok {
				m.diagnostics = newDiagnosticsView(s, m.width, m.height)
				return m, nil
			}
		case "enter":
			if s, ok := m.list.SelectedItem().(server); ok && !m.checking {
				m.checking = true
				m.status = m.lang.text("Подключение к ", "Connecting to ") + s.Name + "…"
				return m, func() tea.Msg {
					output, err := uptime(s, m.lang)
					return uptimeResult{serverName: s.Name, output: output, err: err}
				}
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func terminalText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
}

func (m *model) View() tea.View {
	content := m.list.View() + m.lang.text("\n↑/↓ выбор  / поиск  a добавить  e править  d удалить  Enter uptime  x диагностика  m сценарии  Ctrl+C выход\n", "\n↑/↓ select  / search  a add  e edit  d delete  Enter uptime  x diagnostics  m workflows  Ctrl+C quit\n") + terminalText(m.status)
	if m.showScenarios {
		content = m.scenarios.View() + m.lang.text("\n↑/↓ выбор  Enter открыть  Esc серверы  Ctrl+C выход\n", "\n↑/↓ select  Enter open  Esc servers  Ctrl+C quit\n")
	}
	if m.log != nil {
		content = m.log.view()
	}
	if m.maintenance != nil {
		content = m.maintenance.view(m.lang)
	}
	if m.disk != nil {
		content = m.disk.view(m.lang)
	}
	if m.memory != nil {
		content = m.lang.text("ОЗУ и swap", "RAM and swap") + "\n" + m.memory.View() +
			m.lang.text("\n↑/↓ прокрутка  r обновить  Esc назад", "\n↑/↓ scroll  r refresh  Esc back")
	}
	if m.diagnostics != nil {
		content = m.diagnostics.view(m.lang)
	}
	if m.form != nil {
		content = m.form.View() + m.lang.text("\nEsc отмена  Ctrl+C выход", "\nEsc cancel  Ctrl+C quit")
	}
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}
