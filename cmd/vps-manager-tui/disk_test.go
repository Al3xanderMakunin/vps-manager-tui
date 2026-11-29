package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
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
