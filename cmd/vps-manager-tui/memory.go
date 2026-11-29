package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/viewport"
)

func memoryReport(lang language) (string, error) {
	if runtime.GOOS != "linux" {
		return lang.text("Состояние памяти доступно на Linux.", "Memory status is available on Linux."), nil
	}
	meminfo, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return "", err
	}
	swaps, err := os.ReadFile("/proc/swaps")
	if err != nil {
		return "", err
	}
	return formatMemoryReport(string(meminfo), string(swaps), lang), nil
}

func formatMemoryReport(meminfo, swaps string, lang language) string {
	values := make(map[string]uint64)
	for line := range strings.SplitSeq(meminfo, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 || fields[2] != "kB" {
			continue
		}
		if value, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
			values[strings.TrimSuffix(fields[0], ":")] = value
		}
	}
	size := func(value uint64) string {
		return fmt.Sprintf("%.1f %s", float64(value)/1024, lang.text("МиБ", "MiB"))
	}
	field := func(name string) string {
		value, ok := values[name]
		if !ok {
			return "—"
		}
		return size(value)
	}
	used := func(totalKey, availableKey string) string {
		total, hasTotal := values[totalKey]
		available, hasAvailable := values[availableKey]
		if !hasTotal || !hasAvailable {
			return "—"
		}
		return size(total - min(total, available))
	}

	var report strings.Builder
	fmt.Fprintf(&report, lang.text("ОЗУ\n  Всего: %s\n  Использовано: %s\n  Доступно: %s\n  Буферы: %s\n  Кэш: %s\n\n",
		"RAM\n  Total: %s\n  Used: %s\n  Available: %s\n  Buffers: %s\n  Cache: %s\n\n"),
		field("MemTotal"), used("MemTotal", "MemAvailable"), field("MemAvailable"), field("Buffers"), field("Cached"))
	fmt.Fprintf(&report, lang.text("Подкачка (swap)\n  Всего: %s\n  Использовано: %s\n  Свободно: %s\n",
		"Swap\n  Total: %s\n  Used: %s\n  Free: %s\n"),
		field("SwapTotal"), used("SwapTotal", "SwapFree"), field("SwapFree"))

	_, entries, _ := strings.Cut(swaps, "\n")
	if strings.TrimSpace(entries) == "" {
		report.WriteString(lang.text("  Активных устройств и файлов нет.", "  No active devices or files."))
	}
	for line := range strings.SplitSeq(entries, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 5 {
			kind := lang.text("раздел", "partition")
			switch {
			case fields[1] == "file":
				kind = lang.text("файл", "file")
			case strings.HasPrefix(fields[0], "/dev/zram"):
				kind = "ZRAM"
			}
			fmt.Fprintf(&report, "  %s (%s)\n", terminalText(fields[0]), kind)
		}
	}
	return strings.TrimRight(report.String(), "\n")
}

func (m *model) openMemory() {
	v := viewport.New(viewport.WithWidth(max(1, m.width)), viewport.WithHeight(max(1, m.height-3)))
	v.SoftWrap = true
	m.memory = &v
	m.refreshMemory()
}

func (m *model) refreshMemory() {
	report, err := memoryReport(m.lang)
	if err != nil {
		report = m.lang.text("Не удалось прочитать состояние памяти — ", "Could not read memory status — ") + terminalText(err.Error())
	}
	m.memory.SetContent(report)
}
