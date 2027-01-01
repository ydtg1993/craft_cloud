package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBrowserLaunch(t *testing.T) {
	const url = "https://my.telegram.org/apps"
	for _, tc := range []struct {
		name, xdg, gio string
		wantError      bool
	}{
		{"default", "0", "", false},
		{"fallback", "4", "0", false},
		{"both fail", "4", "1", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			t.Setenv("RECORD", filepath.Join(dir, "record"))
			for cmd, status := range map[string]string{"xdg-open": tc.xdg, "gio": tc.gio} {
				script := "#!/bin/sh\necho \"" + cmd + " $*\" >> \"$RECORD\"\nexit " + status + "\n"
				if err := os.WriteFile(filepath.Join(dir, cmd), []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := openWithCommands(url); (err != nil) != tc.wantError {
				t.Fatalf("open: %v", err)
			}
			want := "xdg-open " + url + "\n"
			if tc.gio != "" {
				want += "gio open " + url + "\n"
			}
			got, err := os.ReadFile(os.Getenv("RECORD"))
			if err != nil || string(got) != want {
				t.Fatalf("got %q, %v, want %q", got, err, want)
			}
		})
	}
}
