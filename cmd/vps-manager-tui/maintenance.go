package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"

	tea "charm.land/bubbletea/v2"
)

type maintenanceView struct {
	confirming string
	status     string
}

type systemUpdateResult struct{ err error }
type motdInstallResult struct{ err error }

func (m *model) updateMaintenance(key string) tea.Cmd {
	view := m.maintenance
	if view.confirming != "" {
		switch key {
		case "y", "Y", "д", "Д":
			action := view.confirming
			view.confirming = ""
			view.status = ""
			if action == "2" {
				return runMOTDInstall(m.lang)
			}
			return runSystemUpdate(m.lang)
		case "n", "N", "н", "Н", "esc":
			view.confirming = ""
		}
		return nil
	}
	switch key {
	case "1", "2":
		view.confirming = key
	case "3":
		view.status = ""
		return m.beszelForm()
	case "esc":
		m.maintenance = nil
	}
	return nil
}

func (v *maintenanceView) view(lang language) string {
	switch v.confirming {
	case "1":
		return lang.text("Обновить систему?\n\nAPT обновит списки пакетов, предложит обновление и удаление ненужных пакетов, затем очистит кэш.\n\n[y] Продолжить  [n/Esc] Отмена", "Update the system?\n\nAPT will refresh package lists, prompt to upgrade packages and remove unused ones, then clean up the cache.\n\n[y] Continue  [n/Esc] Cancel")
	case "2":
		return lang.text("Установить кастомный MOTD на этой машине?\n\nСкрипт с dignezzz.github.io будет запущен с правами root и параметром --force.\n\n[y] Установить  [n/Esc] Отмена", "Install a custom MOTD on this machine?\n\nThe script from dignezzz.github.io will run as root with --force.\n\n[y] Install  [n/Esc] Cancel")
	}
	return lang.text("Сервисное меню\n\n[1] Обновить систему (APT)\n[2] Установить кастомный MOTD\n[3] Установить Beszel Agent\n\nEsc назад\n", "Maintenance\n\n[1] Update the system (APT)\n[2] Install custom MOTD\n[3] Install Beszel Agent\n\nEsc back\n") + terminalText(v.status)
}

func runMOTDInstall(lang language) tea.Cmd {
	complete := func(err error) tea.Msg { return motdInstallResult{err: err} }
	if runtime.GOOS != "linux" {
		return func() tea.Msg {
			return complete(errors.New(lang.text("установка MOTD доступна на Linux", "MOTD installation is available on Linux")))
		}
	}

	const install = `script=$(wget -qO- https://dignezzz.github.io/server/dashboard.sh) &&
test -n "$script" &&
/bin/bash <(printf '%s\n' "$script") --force`
	cmd := exec.Command("/bin/bash", "-c", install)
	if os.Geteuid() != 0 {
		cmd = exec.Command("/usr/bin/sudo", "--", "/bin/bash", "-c", install)
	}
	return tea.ExecProcess(cmd, complete)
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

func runSystemUpdate(lang language) tea.Cmd {
	complete := func(err error) tea.Msg { return systemUpdateResult{err: err} }
	if runtime.GOOS != "linux" {
		return func() tea.Msg {
			return complete(errors.New(lang.text("обновление APT доступно на Linux", "APT updates are available on Linux")))
		}
	}
	path, err := exec.LookPath("/usr/bin/apt-get")
	if err != nil {
		return func() tea.Msg {
			return complete(errors.New(lang.text("apt-get не найден", "apt-get was not found")))
		}
	}
	update := &aptUpdate{aptPath: path}
	if os.Geteuid() != 0 {
		update.sudoPath, err = exec.LookPath("/usr/bin/sudo")
		if err != nil {
			return func() tea.Msg {
				return complete(errors.New(lang.text("для обновления нужны права root или sudo", "updating requires root or sudo")))
			}
		}
	}
	return tea.Exec(update, complete)
}
