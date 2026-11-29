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
type aptCacheCleanResult struct{ err error }
type journalCleanResult struct{ err error }
type motdInstallResult struct{ err error }
type dockerInstallResult struct{ err error }

func (m *model) updateMaintenance(key string) tea.Cmd {
	view := m.maintenance
	if view.confirming != "" {
		switch key {
		case "y", "Y", "д", "Д":
			action := view.confirming
			view.confirming = ""
			view.status = ""
			switch action {
			case "2":
				return runMOTDInstall(m.lang)
			case "4":
				return runDockerInstall(m.lang)
			case "5":
				return runAPTCacheClean(m.lang)
			case "6":
				return runJournalClean(m.lang)
			}
			return runSystemUpdate(m.lang)
		case "n", "N", "н", "Н", "esc":
			view.confirming = ""
		}
		return nil
	}
	switch key {
	case "1", "2", "4", "5", "6":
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
	case "4":
		return lang.text("Установить Docker на этой машине?\n\nСкрипт с get.docker.com будет запущен с правами root.\n\n[y] Установить  [n/Esc] Отмена", "Install Docker on this machine?\n\nThe script from get.docker.com will run as root.\n\n[y] Install  [n/Esc] Cancel")
	case "5":
		return lang.text("Очистить кэш APT на этой машине?\n\nAPT удалит скачанные архивы пакетов из кэша.\n\n[y] Очистить  [n/Esc] Отмена", "Clear the APT cache on this machine?\n\nAPT will remove downloaded package archives from its cache.\n\n[y] Clear cache  [n/Esc] Cancel")
	case "6":
		return lang.text("Очистить архивы системного журнала на этой машине?\n\nБудут удалены архивы старше 3 суток. Самые старые из оставшихся будут удалены, если объём архивов превышает 100 МиБ. Активные файлы журнала сохранятся.\n\n[y] Очистить  [n/Esc] Отмена", "Clean up archived system journals on this machine?\n\nArchived files older than 3 days will be deleted. The oldest remaining archives will be removed if the archives exceed 100 MiB. Active journal files will be kept.\n\n[y] Clean up  [n/Esc] Cancel")
	}
	return lang.text("Сервисное меню\n\n[1] Обновить систему (APT)\n[2] Установить кастомный MOTD\n[3] Установить Beszel Agent\n[4] Установить Docker\n[5] Очистить кэш APT\n[6] Очистить архивы системного журнала\n\nEsc назад\n", "Maintenance\n\n[1] Update the system (APT)\n[2] Install custom MOTD\n[3] Install Beszel Agent\n[4] Install Docker\n[5] Clear the APT cache\n[6] Clean up archived system journals\n\nEsc back\n") + terminalText(v.status)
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

func runDockerInstall(lang language) tea.Cmd {
	complete := func(err error) tea.Msg { return dockerInstallResult{err: err} }
	if runtime.GOOS != "linux" {
		return func() tea.Msg {
			return complete(errors.New(lang.text("установка Docker доступна на Linux", "Docker installation is available on Linux")))
		}
	}

	const install = `script=$(curl -fsSL https://get.docker.com) &&
test -n "$script" &&
printf '%s\n' "$script" | /bin/sh`
	cmd := exec.Command("/bin/sh", "-c", install)
	if os.Geteuid() != 0 {
		cmd = exec.Command("/usr/bin/sudo", "--", "/bin/sh", "-c", install)
	}
	return tea.ExecProcess(cmd, complete)
}

type aptOperation struct {
	aptPath  string
	steps    []string
	sudoPath string
	stdin    io.Reader
	stdout   io.Writer
	stderr   io.Writer
}

func (u *aptOperation) SetStdin(r io.Reader)  { u.stdin = r }
func (u *aptOperation) SetStdout(w io.Writer) { u.stdout = w }
func (u *aptOperation) SetStderr(w io.Writer) { u.stderr = w }

func (u *aptOperation) Run() error {
	for _, step := range u.steps {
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
	return runAPT(lang, []string{"update", "upgrade", "full-upgrade", "autoremove", "autoclean"}, func(err error) tea.Msg {
		return systemUpdateResult{err: err}
	})
}

func runAPTCacheClean(lang language) tea.Cmd {
	return runAPT(lang, []string{"clean"}, func(err error) tea.Msg {
		return aptCacheCleanResult{err: err}
	})
}

func runAPT(lang language, steps []string, complete tea.ExecCallback) tea.Cmd {
	if runtime.GOOS != "linux" {
		return func() tea.Msg {
			return complete(errors.New(lang.text("операции APT доступны на Linux", "APT operations are available on Linux")))
		}
	}
	path, err := exec.LookPath("/usr/bin/apt-get")
	if err != nil {
		return func() tea.Msg {
			return complete(errors.New(lang.text("apt-get не найден", "apt-get was not found")))
		}
	}
	operation := &aptOperation{aptPath: path, steps: steps}
	if os.Geteuid() != 0 {
		operation.sudoPath, err = exec.LookPath("/usr/bin/sudo")
		if err != nil {
			return func() tea.Msg {
				return complete(errors.New(lang.text("для операций APT нужны права root или sudo", "APT operations require root or sudo")))
			}
		}
	}
	return tea.Exec(operation, complete)
}

func runJournalClean(lang language) tea.Cmd {
	complete := func(err error) tea.Msg { return journalCleanResult{err: err} }
	if runtime.GOOS != "linux" {
		return func() tea.Msg {
			return complete(errors.New(lang.text("очистка системного журнала доступна на Linux", "system journal cleanup is available on Linux")))
		}
	}
	journalctl, err := exec.LookPath("/usr/bin/journalctl")
	if err != nil {
		return func() tea.Msg {
			return complete(errors.New(lang.text("journalctl не найден", "journalctl was not found")))
		}
	}

	args := []string{"--vacuum-time=3d", "--vacuum-size=100M"}
	if os.Geteuid() == 0 {
		return tea.ExecProcess(exec.Command(journalctl, args...), complete)
	}
	sudo, err := exec.LookPath("/usr/bin/sudo")
	if err != nil {
		return func() tea.Msg {
			return complete(errors.New(lang.text("для очистки системного журнала нужны права root или sudo", "system journal cleanup requires root or sudo")))
		}
	}
	return tea.ExecProcess(exec.Command(sudo, append([]string{"--", journalctl}, args...)...), complete)
}
