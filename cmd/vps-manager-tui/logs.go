package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

const (
	defaultLogPath = "/var/log/vps-manager.log"
	logLineLimit   = 50
	logReadLimit   = 64 * 1024
)

type logView struct {
	path     string
	viewport viewport.Model
	status   string
}

type logSnapshot struct {
	view    *logView
	content string
	err     error
}

func readLogTail(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("журнал должен быть обычным файлом")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	info, err = file.Stat()
	if err != nil {
		return "", err
	}
	offset := max(0, info.Size()-logReadLimit)
	if offset > 0 {
		// Include the preceding byte to detect a line boundary at the read limit.
		offset--
	}
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(file, logReadLimit+1))
	if err != nil {
		return "", err
	}
	content := string(data)
	if info.Size() > logReadLimit && len(content) > 0 {
		preceding := content[0]
		content = content[1:]
		if preceding != '\n' {
			content = "… " + strings.ToValidUTF8(content, "�")
		}
	}
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	lines = lines[max(0, len(lines)-logLineLimit):]
	for i, line := range lines {
		lines[i] = terminalText(strings.TrimSuffix(line, "\r"))
	}
	return strings.Join(lines, "\n"), nil
}

func (l *logView) snapshot() tea.Msg {
	content, err := readLogTail(l.path)
	return logSnapshot{view: l, content: content, err: err}
}

func (l *logView) refresh(msg logSnapshot) tea.Cmd {
	follow := l.viewport.AtBottom()
	l.status = ""
	if msg.err != nil {
		l.status = terminalText(msg.err.Error())
	}
	if l.viewport.GetContent() != msg.content {
		l.viewport.SetContent(msg.content)
		if follow {
			l.viewport.GotoBottom()
		}
	}
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return l.snapshot() })
}

func (l *logView) view() string {
	return "Журнал VPS Manager — " + terminalText(l.path) + "\n" + l.viewport.View() +
		"\n↑/↓ прокрутка  Esc или Ctrl+C назад\n" + l.status
}
