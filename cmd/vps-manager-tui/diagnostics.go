package main

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

// These commands run as the configured SSH user on the selected Linux server.
const diskDiagnostics = `export LC_ALL=C
printf '%s\n' '===== DISK / ====='
df -h / || exit
printf '\n%s\n' '===== TOP 5 DIRECTORIES IN /var ====='
if ! command -v du >/dev/null 2>&1; then
    printf '%s\n' 'du: command not found' >&2
    exit 127
fi
du -h /var | sort -hr | head -n 5`

const loadDiagnostics = `export LC_ALL=C
printf '%s\n' '===== LOAD AVERAGE ====='
uptime || exit
printf '\n%s\n' '===== TOP 5 PROCESSES BY CPU ====='
processes=$(ps -eo pid,user,pcpu,pmem,comm --sort=-pcpu) || exit
printf '%s\n' "$processes" | head -n 6
printf '\n%s\n' '===== IPV4 ADDRESSES AND ROUTES ====='
ip -4 addr show || exit
ip -4 route show`

type diagnosticsView struct {
	server   server
	viewport viewport.Model
	busy     bool
}

type diagnosticsResult struct {
	view   *diagnosticsView
	output string
	err    error
}

func newDiagnosticsView(s server, width, height int) *diagnosticsView {
	v := viewport.New(viewport.WithWidth(max(1, width)), viewport.WithHeight(max(1, height-3)))
	v.SoftWrap = true
	return &diagnosticsView{server: s, viewport: v}
}

func (m *model) updateDiagnostics(key tea.KeyPressMsg) tea.Cmd {
	v := m.diagnostics
	var command string
	switch key.String() {
	case "esc":
		m.diagnostics = nil
		return nil
	case "1":
		command = diskDiagnostics
	case "2":
		command = loadDiagnostics
	default:
		var cmd tea.Cmd
		v.viewport, cmd = v.viewport.Update(key)
		return cmd
	}
	if v.busy {
		return nil
	}
	v.busy = true
	v.viewport.SetContent(m.lang.text("Собираем данные…", "Collecting diagnostics…"))
	v.viewport.GotoTop()
	lang := m.lang
	return func() tea.Msg {
		output, err := runSSH(v.server, command, lang)
		return diagnosticsResult{view: v, output: output, err: err}
	}
}

func (v *diagnosticsView) showResult(result diagnosticsResult, lang language) {
	v.busy = false
	lines := strings.Split(result.output, "\n")
	for i, line := range lines {
		lines[i] = terminalText(line)
	}
	output := strings.Join(lines, "\n")
	if result.err != nil {
		status := fmt.Sprintf(lang.text("Диагностика прервана — %v", "Diagnostics stopped — %v"), result.err)
		output = strings.TrimSpace(output + "\n\n" + terminalText(status))
	}
	v.viewport.SetContent(output)
	v.viewport.GotoTop()
}

func (v *diagnosticsView) view(lang language) string {
	return lang.text("Диагностика — ", "Diagnostics — ") + v.server.Title() + "\n" + v.viewport.View() +
		lang.text("\n[1] Диск  [2] Нагрузка и сеть  ↑/↓ прокрутка  Esc назад", "\n[1] Disk  [2] Load and network  ↑/↓ scroll  Esc back")
}
