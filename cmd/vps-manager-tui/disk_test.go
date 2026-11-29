package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestLargestDiskEntries(t *testing.T) {
	var output strings.Builder
	for i := range 11 {
		fmt.Fprintf(&output, "%d\t/root/file-%d\x00", i, i)
	}
	output.WriteString("20\t/root/file\twith\nwhitespace\x00999\t/root\x00999\t/root/nested/child\x00invalid\t/root/bad\x00")
	want := []diskEntry{{name: "file\twith\nwhitespace", bytes: 20}}
	for i := 10; i >= 2; i-- {
		want = append(want, diskEntry{name: fmt.Sprintf("file-%d", i), bytes: uint64(i)})
	}
	if got := largestDiskEntries(output.String(), "/root"); !slices.Equal(got, want) {
		t.Fatalf("entries = %v, want %v", got, want)
	}
}

func TestDiskDirectoryNavigation(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux du")
	}
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(child, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}

	m := newModel("", nil, false, language("en"))
	m.openDisk()
	m.Update(m.scanDisk(root)())
	page := m.disk.currentPage()
	if got := len(page.entries); got != 2 {
		t.Fatalf("root has %d entries, want 2", got)
	}
	for i, entry := range page.entries {
		key := tea.KeyPressMsg{Code: rune('1' + i)}
		_, cmd := m.Update(key)
		if entry.name == "link" {
			if cmd != nil || m.disk.currentPage() != page {
				t.Fatal("followed a symbolic link")
			}
			continue
		}
		if cmd == nil {
			t.Fatal("directory key did not start a scan")
		}
		result := cmd()
		m.Update(result)
		if got := m.disk.currentPage().path; got != child {
			t.Fatalf("current path = %q, want %q", got, child)
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		m.Update(result)
		if m.disk.currentPage() != page || m.disk.viewport.GetContent() != page.report {
			t.Fatal("returning did not restore the parent report")
		}
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if got := m.disk.currentPage().path; got != "" {
		t.Fatalf("current path = %q, want directory picker", got)
	}
}
