package main

import (
	"fmt"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/list"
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
	configPath string
	servers    []server
	list       list.Model
	form       *huh.Form
	draft      *server
	status     string
	checking   bool
}

func newModel(configPath string, servers []server, nerdIcons bool) *model {
	items := make([]list.Item, 0, len(servers))
	for _, s := range servers {
		items = append(items, s)
	}
	accent := lipgloss.Color("#cba6f7")
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(accent).BorderForeground(accent)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(lipgloss.Color("#cdd6f4")).BorderForeground(accent)
	menu := list.New(items, delegate, 60, 16)
	menu.Title = "VPS Manager"
	if nerdIcons {
		menu.Title = "\uf233  " + menu.Title
	}
	menu.Styles.Title = menu.Styles.Title.Background(accent).Foreground(lipgloss.Color("#1e1e2e"))
	menu.SetShowHelp(false)
	return &model{configPath: configPath, servers: servers, list: menu}
}

func (m *model) Init() tea.Cmd { return nil }

func required(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("Заполните поле")
	}
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, max(4, msg.Height-5))
	case uptimeResult:
		m.checking = false
		if msg.err != nil {
			m.status = fmt.Sprintf("%s — %v", msg.serverName, msg.err)
		} else {
			m.status = fmt.Sprintf("%s — %s", msg.serverName, msg.output)
		}
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if msg.String() == "esc" && m.form != nil {
			m.form, m.draft = nil, nil
			return m, nil
		}
	}

	if m.form != nil {
		next, cmd := m.form.Update(msg)
		m.form = next.(*huh.Form)
		switch m.form.State {
		case huh.StateCompleted:
			s := *m.draft
			s.Name = strings.TrimSpace(s.Name)
			s.Host = strings.TrimSpace(s.Host)
			s.User = strings.TrimSpace(s.User)
			s.Key = strings.TrimSpace(s.Key)
			servers := append(m.servers, s)
			if err := saveServers(m.configPath, servers); err != nil {
				m.status = fmt.Sprintf("Не удалось сохранить сервер — %v", err)
			} else {
				m.servers = servers
				m.status = "Сервер добавлен"
				cmd = tea.Batch(cmd, m.list.InsertItem(len(servers)-1, s))
			}
			m.form, m.draft = nil, nil
		case huh.StateAborted:
			m.form, m.draft = nil, nil
		}
		return m, cmd
	}

	if key, ok := msg.(tea.KeyPressMsg); ok && m.list.FilterState() != list.Filtering {
		switch key.String() {
		case "a":
			m.draft = &server{Port: "22"}
			m.form = huh.NewForm(huh.NewGroup(
				huh.NewInput().Title("Название").Value(&m.draft.Name).Validate(required),
				huh.NewInput().Title("Адрес (домен или IP)").Value(&m.draft.Host).Validate(required),
				huh.NewInput().Title("Порт").Value(&m.draft.Port).Validate(validPort),
				huh.NewInput().Title("Пользователь SSH").Value(&m.draft.User).Validate(required),
				huh.NewInput().Title("Путь к приватному ключу").Value(&m.draft.Key).Validate(required),
			)).WithTheme(huh.ThemeFunc(huh.ThemeCatppuccin))
			return m, m.form.Init()
		case "enter":
			if s, ok := m.list.SelectedItem().(server); ok && !m.checking {
				m.checking = true
				m.status = "Подключение к " + s.Name + "…"
				return m, func() tea.Msg {
					output, err := uptime(s)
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
	content := m.list.View() + "\n↑/↓ выбор  / поиск  a добавить  Enter uptime  Ctrl+C выход\n" + terminalText(m.status)
	if m.form != nil {
		content = m.form.View() + "\nEsc отмена  Ctrl+C выход"
	}
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}
