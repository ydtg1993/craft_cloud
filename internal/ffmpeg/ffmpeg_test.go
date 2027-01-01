package ffmpeg

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestBadArchivePreservesPreviousInstall(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, filename())
	if err := os.WriteFile(dest, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	spec := artifact{"fixture.zip", 3, fmt.Sprintf("%x", sha256.Sum256([]byte("abc")))}
	for _, v := range []string{"ab", "abcx", "xyz", "abc"} {
		err := installArchive(context.Background(), strings.NewReader(v), spec, dest)
		if err == nil || v != "abc" && !strings.Contains(err.Error(), "SHA-256") {
			t.Fatalf("bad archive %q: %v", v, err)
		}
		old, err := os.ReadFile(dest)
		if err != nil || string(old) != "previous" {
			t.Fatal("previous executable replaced", err)
		}
		if files, _ := os.ReadDir(dir); len(files) != 1 {
			t.Fatal("temporary files leaked")
		}
	}
}

func TestOnlyExtractRequestedBinary(t *testing.T) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, name := range []string{"ffprobe.exe", "bin/ffmpeg.exe", "ffmpeg.exe"} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte(name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "test.zip")
	if err := os.WriteFile(p, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := extract(context.Background(), p, &out); err != nil || out.String() != "ffmpeg.exe" {
		t.Fatal(out.String(), err)
	}
}

func TestReuseCompatibleTool(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix fixture")
	}
	t.Setenv("CRAFTCLOUD_HOME", t.TempDir())
	p, err := managedPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("#!/bin/sh\necho ' abc aac xyz '\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if Path() != p || Available() {
		t.Fatal("incomplete encoder support accepted")
	}
	if err := os.WriteFile(p, []byte("#!/bin/sh\necho ' abc aac libx264 mjpeg xyz '\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if !Available() {
		t.Fatal("compatible tool not detected")
	}
	if err := Install(context.Background()); err != nil {
		t.Fatal(err)
	}
}
