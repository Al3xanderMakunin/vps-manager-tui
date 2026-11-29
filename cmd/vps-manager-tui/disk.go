package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

var diskRoots = [...]string{"/var/log", "/var/lib/docker", "/var/cache/apt", "/tmp"}

type diskView struct {
	viewport viewport.Model
	path     string
	cancel   context.CancelFunc
}

type diskResult struct {
	view   *diskView
	report string
}

type diskEntry struct {
	name  string
	bytes uint64
}

func largestDiskEntries(output, root string) []diskEntry {
	var entries []diskEntry
	for record := range strings.SplitSeq(output, "\x00") {
		size, path, ok := strings.Cut(record, "\t")
		if !ok || filepath.Dir(path) != root {
			continue
		}
		if bytes, err := strconv.ParseUint(size, 10, 64); err == nil {
			entries = append(entries, diskEntry{name: filepath.Base(path), bytes: bytes})
		}
	}
	slices.SortFunc(entries, func(a, b diskEntry) int {
		if a.bytes != b.bytes {
			if a.bytes > b.bytes {
				return -1
			}
			return 1
		}
		return strings.Compare(a.name, b.name)
	})
	return entries[:min(10, len(entries))]
}

func diskReport(ctx context.Context, root string, lang language) string {
	if runtime.GOOS != "linux" {
		return lang.text("Анализ диска доступен на Linux.", "Disk analysis is available on Linux.")
	}
	output, err := exec.CommandContext(ctx, "/usr/bin/du", "-a", "-x", "-0", "-B1", "-d1", "--", root).Output()
	if ctx.Err() == context.DeadlineExceeded {
		return lang.text("Анализ не завершился за 30 секунд.", "The scan did not finish within 30 seconds.")
	}

	var report strings.Builder
	entries := largestDiskEntries(string(output), root)
	if err != nil {
		fmt.Fprintf(&report, "%s — %s\n\n", lang.text("Анализ завершился с ошибкой, данные могут быть неполными", "Scan failed and results may be incomplete"), terminalText(err.Error()))
		if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
			detail, _, _ := strings.Cut(string(exit.Stderr), "\n")
			fmt.Fprintf(&report, "%s\n\n", terminalText(detail))
		}
	} else if len(entries) == 0 {
		return lang.text("Каталог пуст.", "The directory is empty.")
	}
	for _, entry := range entries {
		fmt.Fprintf(&report, "%10.2f %s  %s\n", float64(entry.bytes)/(1024*1024), lang.text("МиБ", "MiB"), terminalText(entry.name))
	}
	return strings.TrimRight(report.String(), "\n")
}

func (m *model) openDisk() {
	v := viewport.New(viewport.WithWidth(max(1, m.width)), viewport.WithHeight(max(1, m.height-4)))
	v.SoftWrap = true
	v.SetContent(m.lang.text("Выберите каталог для анализа.", "Choose a directory to scan."))
	m.disk = &diskView{viewport: v}
}

func (m *model) updateDisk(key tea.KeyPressMsg) tea.Cmd {
	v := m.disk
	switch key.String() {
	case "esc":
		if v.cancel != nil {
			v.cancel()
		}
		m.disk = nil
	case "1", "2", "3", "4":
		if v.cancel != nil {
			return nil
		}
		index, _ := strconv.Atoi(key.String())
		root := diskRoots[index-1]
		v.path = root
		v.viewport.SetContent(m.lang.text("Анализируем каталог…", "Scanning directory…"))
		v.viewport.GotoTop()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		v.cancel = cancel
		lang := m.lang
		return func() tea.Msg {
			defer cancel()
			return diskResult{view: v, report: diskReport(ctx, root, lang)}
		}
	default:
		var cmd tea.Cmd
		v.viewport, cmd = v.viewport.Update(key)
		return cmd
	}
	return nil
}

func (v *diskView) view(lang language) string {
	title := lang.text("Анализатор диска", "Disk analyzer")
	if v.path != "" {
		title += " — " + v.path
	}
	return title + "\n" + v.viewport.View() + "\n1 /var/log  2 /var/lib/docker  3 /var/cache/apt  4 /tmp" +
		lang.text("\n↑/↓ прокрутка  Esc назад", "\n↑/↓ scroll  Esc back")
}
