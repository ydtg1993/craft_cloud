// Package ffmpeg manages the optional media tool. Network access is limited to
// explicit installation requests and never happens while browsing files.
package ffmpeg

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

const release = "https://github.com/jellyfin/jellyfin-ffmpeg/releases/download/v8.1.4-1/jellyfin-ffmpeg_8.1.4-1_portable_"

type artifact struct {
	suffix string
	size   int64
	sha    string
}

var platforms = map[string]artifact{
	"linux/amd64":   {"linux64-gpl.tar.xz", 61933632, "76c57d490b07fdcba9b36f1537350a7dae02fc3680a11563b113e8a3057f3d55"},
	"windows/amd64": {"win64-clang-gpl.zip", 69315198, "df860b3624794a7b96ceed0010d5929a5a9074172a0ba1d81ba32ee172ba7439"},
	"darwin/arm64":  {"macarm64-gpl.tar.xz", 33180796, "351dd6c83ddf1645faf00e837160ee8f63f64b34722baf593aa10c84c6471d7f"},
}

var installMu sync.Mutex

func filename() string {
	if runtime.GOOS == "windows" {
		return "ffmpeg.exe"
	}
	return "ffmpeg"
}

func managedPath() (string, error) {
	home, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	if override := os.Getenv("CRAFTCLOUD_HOME"); override != "" {
		home = override
	} else {
		home = filepath.Join(home, "CraftCloud-v3")
	}
	return filepath.Abs(filepath.Join(home, "tools", filename()))
}

func Path() string {
	name := filename()
	var paths []string
	if managed, err := managedPath(); err == nil {
		paths = append(paths, managed)
	}
	if exe, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exe), name))
	}
	if runtime.GOOS == "darwin" {
		paths = append(paths, "/opt/homebrew/bin/ffmpeg", "/usr/local/bin/ffmpeg")
	}
	for _, path := range paths {
		if _, err := exec.LookPath(path); err == nil {
			return path
		}
	}
	return name
}

func command(ctx context.Context, path string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, path, args...)
	configure(cmd)
	return cmd
}

func Run(ctx context.Context, args ...string) error {
	return command(ctx, Path(), args...).Run()
}

func available(ctx context.Context, path string) bool {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := command(ctx, path, "-hide_banner", "-encoders").Output()
	if err != nil {
		return false
	}
	for _, name := range []string{"libx264", "aac", "mjpeg"} {
		if !bytes.Contains(out, []byte(" "+name+" ")) {
			return false
		}
	}
	return true
}

func Available() bool { return available(context.Background(), Path()) }

// An existing compatible installation wins. Publish the new executable only
// after verifying the archive, extracting one fixed file and probing encoders.
func Install(ctx context.Context) error {
	if !installMu.TryLock() {
		return errors.New("FFmpeg installation already running")
	}
	defer installMu.Unlock()
	if available(ctx, Path()) {
		return nil
	}
	spec, ok := platforms[runtime.GOOS+"/"+runtime.GOARCH]
	if !ok {
		return errors.New("unsupported FFmpeg platform")
	}
	dest, err := managedPath()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, release+spec.suffix, nil)
	if err != nil {
		return err
	}
	client := http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 5 {
			return errors.New("invalid FFmpeg redirect")
		}
		return nil
	}}
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("FFmpeg download failed, check network access to GitHub")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("FFmpeg download: HTTP %d", resp.StatusCode)
	}
	return installArchive(ctx, resp.Body, spec, dest)
}

func installArchive(ctx context.Context, r io.Reader, spec artifact, dest string) error {
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	work, err := os.MkdirTemp(dir, ".install-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	archive := filepath.Join(work, spec.suffix)
	f, err := os.OpenFile(archive, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, spec.size+1))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if n != spec.size || fmt.Sprintf("%x", h.Sum(nil)) != spec.sha {
		return errors.New("FFmpeg SHA-256 verification failed")
	}
	path := filepath.Join(work, filename())
	out, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0700)
	if err != nil {
		return err
	}
	err = extract(ctx, archive, out)
	closeErr = out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if !available(ctx, path) {
		return errors.New("FFmpeg encoder check failed")
	}
	return os.Rename(path, dest)
}

func extract(ctx context.Context, archive string, out io.Writer) error {
	if filepath.Ext(archive) == ".zip" {
		z, err := zip.OpenReader(archive)
		if err != nil {
			return err
		}
		defer z.Close()
		src, err := z.Open("ffmpeg.exe")
		if err != nil {
			return err
		}
		defer src.Close()
		_, err = io.Copy(out, src)
		return err
	}
	// Both BSD tar (macOS) and GNU tar read .tar.xz by magic. Do not
	// extract paths from the archive onto the user's filesystem.
	cmd := exec.CommandContext(ctx, "/usr/bin/tar", "-xOf", archive, "ffmpeg")
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	cmd.Stdout = out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("extract FFmpeg with tar and xz: %w", err)
	}
	return nil
}
