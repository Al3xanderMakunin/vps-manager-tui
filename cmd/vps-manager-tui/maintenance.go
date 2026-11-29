package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"

	tea "charm.land/bubbletea/v2"
)

type maintenanceView struct {
	confirming bool
	status     string
}

type systemUpdateResult struct{ err error }

func (m *model) updateMaintenance(key string) tea.Cmd {
	view := m.maintenance
	if view.confirming {
		switch key {
		case "y", "Y", "д", "Д":
			view.confirming = false
			view.status = ""
			return runSystemUpdate()
		case "n", "N", "н", "Н", "esc":
			view.confirming = false
		}
		return nil
	}
	switch key {
	case "1":
		view.confirming = true
	case "2":
		return m.runBashScenario("4")
	case "esc":
		m.maintenance = nil
	}
	return nil
}

func (v *maintenanceView) view() string {
	if v.confirming {
		return "Обновить систему?\n\nAPT обновит списки пакетов, предложит обновление и удаление ненужных пакетов, затем очистит кэш.\n\n[y] Продолжить  [n/Esc] Отмена"
	}
	return "Сервисное меню\n\n[1] Обновить систему (APT)\n[2] Настройки сети, тесты и архивные репозитории (Bash)\n\nEsc назад\n" + terminalText(v.status)
}

type aptUpdate struct {
	aptPath  string
	sudoPath string
	stdin    io.Reader
	stdout   io.Writer
	stderr   io.Writer
}

func (u *aptUpdate) SetStdin(r io.Reader)  { u.stdin = r }
func (u *aptUpdate) SetStdout(w io.Writer) { u.stdout = w }
func (u *aptUpdate) SetStderr(w io.Writer) { u.stderr = w }

func (u *aptUpdate) Run() error {
	for _, step := range []string{"update", "upgrade", "full-upgrade", "autoremove", "autoclean"} {
		args := []string{step}
		if step == "update" {
			args = append(args, "-o", "APT::Update::Error-Mode=any")
		}
		path := u.aptPath
		if u.sudoPath != "" {
			path = u.sudoPath
			args = append([]string{"--", u.aptPath}, args...)
		}
		fmt.Fprintf(u.stdout, "\napt-get %s\n", step)
		cmd := exec.Command(path, args...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = u.stdin, u.stdout, u.stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("apt-get %s: %w", step, err)
		}
	}
	return nil
}

func runSystemUpdate() tea.Cmd {
	complete := func(err error) tea.Msg { return systemUpdateResult{err: err} }
	if runtime.GOOS != "linux" {
		return func() tea.Msg { return complete(fmt.Errorf("обновление APT доступно на Linux")) }
	}
	path, err := exec.LookPath("/usr/bin/apt-get")
	if err != nil {
		return func() tea.Msg { return complete(fmt.Errorf("apt-get не найден")) }
	}
	update := &aptUpdate{aptPath: path}
	if os.Geteuid() != 0 {
		update.sudoPath, err = exec.LookPath("/usr/bin/sudo")
		if err != nil {
			return func() tea.Msg {
				return complete(fmt.Errorf("для обновления нужны права root или sudo"))
			}
		}
	}
	return tea.Exec(update, complete)
}
