package main

import (
	"strings"
	"testing"
)

func TestFormatMemoryReport(t *testing.T) {
	const meminfo = "MemTotal: 4194304 kB\nMemAvailable: 3145728 kB\nBuffers: 8192 kB\nCached: 32768 kB\nSwapTotal: 1048576 kB\nSwapFree: 786432 kB\n"
	const swaps = "Filename Type Size Used Priority\n/dev/zram0 partition 524288 262144 100\n/swapfile file 524288 0 -2\n"
	got := formatMemoryReport(meminfo, swaps, language("en"))
	for _, want := range []string{"Used: 1024.0 MiB", "Available: 3072.0 MiB", "Buffers: 8.0 MiB", "Cache: 32.0 MiB", "Used: 256.0 MiB", "/dev/zram0 (ZRAM)", "/swapfile (file)"} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in report:\n%s", want, got)
		}
	}
}

func TestFormatMemoryReportWithoutSwapOrAvailableMemory(t *testing.T) {
	got := formatMemoryReport("MemTotal: 1024 kB\nSwapTotal: 0 kB\nSwapFree: 0 kB\n", "Filename Type Size Used Priority\n", language("en"))
	for _, want := range []string{"Used: —", "Used: 0.0 MiB", "No active devices or files."} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in report:\n%s", want, got)
		}
	}
}
