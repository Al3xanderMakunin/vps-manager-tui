package main

import tea "charm.land/bubbletea/v2"

type language string

const (
	russian language = "ru"
	english language = "en"
)

func (l language) text(ru, en string) string {
	if l == english {
		return en
	}
	return ru
}

type languagePicker struct {
	selected language
	start    func(language) (*model, error)
	size     tea.WindowSizeMsg
	err      error
}

func (p *languagePicker) Init() tea.Cmd { return nil }

func (p *languagePicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.size = msg
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "ctrl+c":
			return p, tea.Quit
		case "up", "down", "tab":
			if p.selected == russian {
				p.selected = english
			} else {
				p.selected = russian
			}
		case "1", "2", "enter":
			switch msg.String() {
			case "1":
				p.selected = russian
			case "2":
				p.selected = english
			}
			m, err := p.start(p.selected)
			if err != nil {
				p.err = err
				return p, tea.Quit
			}
			if p.size.Width > 0 && p.size.Height > 0 {
				return m.Update(p.size)
			}
			return m, m.Init()
		}
	}
	return p, nil
}

func (p *languagePicker) View() tea.View {
	options := p.selected.text("› 1 Русский\n  2 English", "  1 Русский\n› 2 English")
	view := tea.NewView("Выберите язык / Choose a language\n\n" + options +
		"\n\n↑/↓  Enter  Esc")
	view.AltScreen = true
	return view
}
