package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAPTUpdate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX test fixture")
	}
	for _, tt := range []struct {
		name     string
		steps    []string
		failStep string
		want     string
	}{
		{
			name:  "success",
			steps: []string{"update", "upgrade", "full-upgrade", "autoremove", "autoclean"},
			want:  "update -o APT::Update::Error-Mode=any\nupgrade\nfull-upgrade\nautoremove\nautoclean\n",
		},
		{
			name:     "stops on failure",
			steps:    []string{"update", "upgrade"},
			failStep: "update",
			want:     "update -o APT::Update::Error-Mode=any\n",
		},
		{name: "cache clean only", steps: []string{"clean"}, want: "clean\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("VPS_TEST_APT_FAIL_STEP", tt.failStep)
			path := filepath.Join(t.TempDir(), "apt-get")
			script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >&2\n[ \"$1\" != \"$VPS_TEST_APT_FAIL_STEP\" ]\n"
			if err := os.WriteFile(path, []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			var commands bytes.Buffer
			update := aptOperation{aptPath: path, steps: tt.steps, stdout: io.Discard, stderr: &commands}
			err := update.Run()
			if tt.failStep == "" && err != nil {
				t.Fatal(err)
			}
			if tt.failStep != "" && (err == nil || !strings.Contains(err.Error(), "apt-get "+tt.failStep)) {
				t.Fatalf("expected failure at %s, got %v", tt.failStep, err)
			}
			if commands.String() != tt.want {
				t.Fatalf("commands = %q, want %q", commands.String(), tt.want)
			}
		})
	}
}
