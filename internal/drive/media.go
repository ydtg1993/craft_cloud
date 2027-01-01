package drive

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"craftcloud/internal/ffmpeg"
)

func copyFile(ctx context.Context, src, dst string, p Progress) error {
	return copyVerified(ctx, src, dst, p, "")
}
func copyVerified(ctx context.Context, src, dst string, p Progress, expected string) (err error) {
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return e
	}
	o, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer func() {
		o.Close()
		if err != nil {
			os.Remove(dst)
		}
	}()
	var writer io.Writer = o
	digest := sha256.New()
	if expected != "" {
		writer = io.MultiWriter(o, digest)
	}
	var written int64
	buf := make([]byte, 256*1024)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, e := f.Read(buf)
		if n > 0 {
			if _, er := writer.Write(buf[:n]); er != nil {
				return er
			}
			written += int64(n)
			if p != nil {
				p(written, info.Size())
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if written != info.Size() {
		return errors.New("源文件大小发生变化")
	}
	if expected != "" && hex.EncodeToString(digest.Sum(nil)) != expected {
		return errors.New("源文件内容已变化，请重新扫描")
	}
	return o.Sync()
}

// Local is an isolated, persistent offline workspace. No Telegram calls.
type Local struct{ Dir string }

func (l Local) Create(ctx context.Context, name string) (string, error) { return ID(), nil }
func (l Local) Rename(ctx context.Context, n Node, name string) error   { return nil }
func (l Local) Delete(ctx context.Context, n Node) error {
	if !safeID(n.Chat) {
		return errors.New("invalid local vault")
	}
	dir := filepath.Join(l.Dir, n.Chat)
	if n.Dir {
		if n.Chat == "me" {
			return errors.New("system folder")
		}
		return os.RemoveAll(dir)
	}
	if !safeID(n.FileID) {
		return errors.New("invalid local item")
	}
	err := os.Remove(filepath.Join(dir, n.FileID))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
func safeID(id string) bool {
	if id == "me" {
		return true
	}
	_, e := hex.DecodeString(id)
	return len(id) == 32 && e == nil
}
func (l Local) Upload(ctx context.Context, n Node, path string, r int64, p Progress) (Node, error) {
	if !safeID(n.Chat) {
		return n, errors.New("invalid local vault")
	}
	dir := filepath.Join(l.Dir, n.Chat)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return n, err
	}
	n.FileID = ID()
	return n, copyFile(ctx, path, filepath.Join(dir, n.FileID), p)
}
func (l Local) Download(ctx context.Context, n Node, path string, p Progress) error {
	if !safeID(n.Chat) || !safeID(n.FileID) {
		return errors.New("旧版文件需要登录对应 Telegram 账号")
	}
	return copyFile(ctx, filepath.Join(l.Dir, n.Chat, n.FileID), path, p)
}

func kind(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp":
		return "image"
	case ".mp4", ".mkv", ".avi", ".mov", ".webm", ".flv", ".m4v":
		return "video"
	case ".mp3", ".m4a", ".wav", ".ogg", ".aac", ".flac":
		return "audio"
	default:
		return "text"
	}
}
func (d *Drive) cache(n Node, suffix string) string {
	key := sha256.Sum256([]byte(n.ID + "|" + n.FileID))
	return filepath.Join(d.path, "cache", fmt.Sprintf("%x", key)+suffix)
}
func exists(path string) bool { s, e := os.Stat(path); return e == nil && s.Size() > 0 }
func (d *Drive) clearMedia(n Node) {
	for _, s := range []string{".jpg", ".mp4", ".m4a", ".raw", ".thumb.jpg"} {
		os.Remove(d.cache(n, s))
	}
}
func (d *Drive) mediaLoop() {
	defer d.wg.Done()
	for {
		select {
		case <-d.ctx.Done():
			return
		case id := <-d.media:
			d.mu.Lock()
			n := d.nodes[id]
			d.generating = true
			d.mu.Unlock()
			if n.Local != "" {
				if st, e := os.Stat(n.Local); e == nil && st.Size() == n.Size && st.ModTime().UnixNano() == n.Modified {
					d.generate(d.ctx, n, n.Local)
				}
			}
			d.mu.Lock()
			d.generating = false
			if exists(d.cache(n, ".thumb.jpg")) {
				d.rev++
			}
			d.mu.Unlock()
		}
	}
}
func (d *Drive) generate(ctx context.Context, n Node, path string) {
	typ := kind(n.Original)
	if typ == "image" {
		f, e := os.Open(path)
		if e != nil {
			return
		}
		defer f.Close()
		meta, _, e := image.DecodeConfig(f)
		if e != nil || int64(meta.Height)*int64(meta.Width) > 50_000_000 {
			return
		}
		f.Seek(0, 0)
		img, _, e := image.Decode(f)
		if e != nil {
			return
		}
		for _, px := range []int{256, 1600} {
			scale := float64(px) / float64(max(meta.Width, meta.Height))
			scale = min(scale, 1)
			out := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(meta.Width)*scale)), max(1, int(float64(meta.Height)*scale))))
			draw.BiLinear.Scale(out, out.Bounds(), img, img.Bounds(), draw.Src, nil)
			s := ".jpg"
			if px == 256 {
				s = ".thumb.jpg"
			}
			dest := d.cache(n, s)
			tmp := dest + ID() + ".part"
			o, e := os.Create(tmp)
			if e != nil {
				return
			}
			e = jpeg.Encode(o, out, &jpeg.Options{Quality: 85})
			o.Close()
			if e == nil {
				os.Rename(tmp, dest)
			}
			os.Remove(tmp)
		}
	}
	run := func(ext string, args ...string) {
		ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
		dest := d.cache(n, ext)
		tmp := dest + ID() + ".part" + ext
		a := append([]string{"-nostdin", "-loglevel", "error", "-protocol_whitelist", "file,pipe", "-i", path}, args...)
		if ffmpeg.Run(ctx, append(a, "-y", tmp)...) == nil {
			os.Rename(tmp, dest)
		}
		os.Remove(tmp)
	}
	if typ == "video" {
		run(".thumb.jpg", "-frames:v", "1", "-vf", "scale=256:-2")
		run(".mp4", "-t", "15", "-vf", "scale=-2:min(480\\,ih)", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-movflags", "+faststart")
	}
	if typ == "audio" {
		run(".m4a", "-t", "30", "-vn", "-c:a", "aac", "-b:a", "64k")
	}
}
func (d *Drive) preview(id string) (Map, error) {
	d.mu.Lock()
	n, ok := d.nodes[id]
	key := "preview:" + id
	if !ok || n.Dir || d.scanning[key] != nil || d.removing(id) {
		d.mu.Unlock()
		return nil, errors.New("项目不存在、正在移除或正在预览")
	}
	ctx, cancel := context.WithCancel(d.ctx)
	d.scanning[key] = cancel
	d.mu.Unlock()
	defer func() { cancel(); d.mu.Lock(); delete(d.scanning, key); delete(d.progress, key); d.mu.Unlock() }()
	k := kind(n.Original)
	clip := map[string]string{"image": ".jpg", "video": ".mp4", "audio": ".m4a"}[k]
	if clip != "" && exists(d.cache(n, clip)) {
		return Map{"Type": k, "Variant": "clip"}, nil
	}
	if n.Size > 100<<20 {
		return nil, errors.New("文件超过 100 MiB，请下载后查看")
	}
	path := d.cache(n, ".raw")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if d.remote == nil {
			return nil, errors.New("离线状态下没有可用缓存")
		}
		d.mu.Lock()
		waitMS := d.pace.Until - time.Now().UnixMilli()
		d.mu.Unlock()
		if waitMS > 0 {
			return nil, Wait{Seconds: int((waitMS + 999) / 1000)}
		}
		if e := d.downloadTo(ctx, n, path, func(done, total int64) {
			if total > 0 {
				d.mu.Lock()
				d.progress[key] = min(100, int(done*100/total))
				d.mu.Unlock()
			}
		}); e != nil {
			d.mu.Lock()
			d.libraryError(e)
			d.mu.Unlock()
			return nil, e
		}
	}
	if k == "text" {
		f, e := os.Open(path)
		if e != nil {
			return nil, e
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, 1<<20))
		if e != nil {
			return nil, e
		}
		if strings.ContainsRune(string(b), 0) {
			return nil, errors.New("不支持该格式，请下载后打开")
		}
		return Map{"Type": k, "Text": strings.ToValidUTF8(string(b), "�")}, nil
	}
	// Recalled files and cleared caches have no upload-time previews. Generate
	// from the downloaded bytes as well, so the player can use the same codecs.
	if clip != "" {
		if !exists(d.cache(n, clip)) {
			d.generate(ctx, n, path)
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			d.mu.Lock()
			d.rev++
			d.mu.Unlock()
		}
		if exists(d.cache(n, clip)) {
			return Map{"Type": k, "Variant": "clip"}, nil
		}
	}
	return Map{"Type": k, "Variant": "raw"}, nil
}

func (d *Drive) ServeMedia(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	d.mu.Lock()
	n, ok := d.nodes[id]
	d.mu.Unlock()
	if !ok || n.Dir {
		http.NotFound(w, r)
		return
	}
	k := kind(n.Original)
	var ext, content string
	switch r.URL.Query().Get("v") {
	case "thumb":
		ext = ".thumb.jpg"
		content = "image/jpeg"
	case "clip":
		ext = map[string]string{"image": ".jpg", "video": ".mp4", "audio": ".m4a"}[k]
		content = map[string]string{"image": "image/jpeg", "video": "video/mp4", "audio": "audio/mp4"}[k]
	case "raw":
		ext = ".raw"
		if k == "text" {
			http.NotFound(w, r)
			return
		}
		content = rawMediaType(k, filepath.Ext(n.Original))
	}
	if ext == "" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", content)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	http.ServeFile(w, r, d.cache(n, ext))
}

// The platform MIME database is optional. Keep fallback types predictable
// for the webview when there is no transcoder or a clip cannot be produced.
func rawMediaType(kind, ext string) string {
	ext = strings.ToLower(ext)
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".mp3":
		return "audio/mpeg"
	case ".m4a":
		return "audio/mp4"
	case ".m4v":
		return "video/mp4"
	case ".mov":
		return "video/quicktime"
	case ".mkv":
		return "video/x-matroska"
	case ".avi":
		return "video/x-msvideo"
	case ".flv":
		return "video/x-flv"
	}
	return kind + "/" + strings.TrimPrefix(ext, ".")
}
