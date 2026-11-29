package main

import (
	"context"
	"fmt"
	"os"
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
	pages    []*diskPage
	cancel   context.CancelFunc
}

type diskPage struct {
	path    string
	report  string
	entries []diskEntry
}

type diskResult struct {
	page    *diskPage
	report  string
	entries []diskEntry
}

type diskEntry struct {
	name  string
	bytes uint64
	isDir bool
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

func diskReport(ctx context.Context, root string, lang language) (string, []diskEntry) {
	if runtime.GOOS != "linux" {
		return lang.text("Анализ диска доступен на Linux.", "Disk analysis is available on Linux."), nil
	}
	output, err := exec.CommandContext(ctx, "/usr/bin/du", "-a", "-x", "-0", "-B1", "-d1", "--", root).Output()
	if ctx.Err() == context.DeadlineExceeded {
		return lang.text("Анализ не завершился за 30 секунд.", "The scan did not finish within 30 seconds."), nil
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
		return lang.text("Каталог пуст.", "The directory is empty."), nil
	}
	for i := range entries {
		entry := &entries[i]
		name := terminalText(entry.name)
		info, err := os.Lstat(filepath.Join(root, entry.name))
		entry.isDir = err == nil && info.IsDir()
		if entry.isDir {
			fmt.Fprintf(&report, "[%d] ", (i+1)%10)
			name += "/"
		} else {
			report.WriteString("    ")
		}
		fmt.Fprintf(&report, "%10.2f %s  %s\n", float64(entry.bytes)/(1024*1024), lang.text("МиБ", "MiB"), name)
	}
	return strings.TrimRight(report.String(), "\n"), entries
}

func (v *diskView) currentPage() *diskPage {
	return v.pages[len(v.pages)-1]
}

func (v *diskView) showPage() {
	v.viewport.SetContent(v.currentPage().report)
	v.viewport.GotoTop()
}

func (m *model) openDisk() {
	v := viewport.New(viewport.WithWidth(max(1, m.width)), viewport.WithHeight(max(1, m.height-4)))
	v.SoftWrap = true
	rootMenu := &diskPage{report: m.lang.text("Выберите каталог для анализа.", "Choose a directory to scan.")}
	m.disk = &diskView{viewport: v, pages: []*diskPage{rootMenu}}
	m.disk.showPage()
}

func (m *model) updateDisk(key tea.KeyPressMsg) tea.Cmd {
	v := m.disk
	switch key.String() {
	case "esc":
		if v.cancel != nil {
			v.cancel()
			v.cancel = nil
		}
		if len(v.pages) == 1 {
			m.disk = nil
		} else {
			v.pages = v.pages[:len(v.pages)-1]
			v.showPage()
		}
	case "0", "1", "2", "3", "4", "5", "6", "7", "8", "9":
		if v.cancel != nil {
			return nil
		}
		digit, _ := strconv.Atoi(key.String())
		page := v.currentPage()
		if page.path == "" {
			if digit >= 1 && digit <= len(diskRoots) {
				return m.scanDisk(diskRoots[digit-1])
			}
			return nil
		}
		index := (digit + 9) % 10
		if index >= len(page.entries) || !page.entries[index].isDir {
			return nil
		}
		path := filepath.Join(page.path, page.entries[index].name)
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() {
			v.viewport.SetContent(m.lang.text("Каталог больше недоступен.", "The directory is no longer available.") + "\n\n" + page.report)
			v.viewport.GotoTop()
			return nil
		}
		return m.scanDisk(path)
	default:
		var cmd tea.Cmd
		v.viewport, cmd = v.viewport.Update(key)
		return cmd
	}
	return nil
}

func (m *model) scanDisk(path string) tea.Cmd {
	v := m.disk
	lang := m.lang
	page := &diskPage{path: path, report: lang.text("Анализируем каталог…", "Scanning directory…")}
	v.pages = append(v.pages, page)
	v.showPage()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	v.cancel = cancel
	return func() tea.Msg {
		defer cancel()
		report, entries := diskReport(ctx, path, lang)
		return diskResult{page: page, report: report, entries: entries}
	}
}

func (v *diskView) view(lang language) string {
	title := lang.text("Анализатор диска", "Disk analyzer")
	choices := "1 /var/log  2 /var/lib/docker  3 /var/cache/apt  4 /tmp"
	if path := v.currentPage().path; path != "" {
		title += " — " + terminalText(path)
		choices = lang.text("Нажмите номер рядом с каталогом, чтобы открыть его.", "Press the number next to a directory to open it.")
	}
	return title + "\n" + v.viewport.View() + "\n" + choices +
		lang.text("\n↑/↓ прокрутка  Esc назад", "\n↑/↓ scroll  Esc back")
}
