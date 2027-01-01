package drive

import (
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"testing"

	"craftcloud/internal/ffmpeg"
)

func TestMediaClips(t *testing.T) {
	if _, err := exec.LookPath(ffmpeg.Path()); err != nil {
		t.Skip("install FFmpeg to test audio and video previews")
	}
	d := localDrive(t)
	for _, test := range []struct{ name, input, ext string }{
		{"silent.wav", "anullsrc=r=44100:cl=mono", ".m4a"},
		{"frame.mp4", "color=c=yellow:s=320x180:r=8", ".mp4"},
	} {
		p := filepath.Join(t.TempDir(), test.name)
		if out, e := exec.Command(ffmpeg.Path(), "-loglevel", "error", "-f", "lavfi", "-i", test.input, "-t", "1", p).CombinedOutput(); e != nil {
			t.Fatalf("%s: %v", out, e)
		}
		n := Node{ID: ID(), Original: test.name, FileID: ID()}
		d.generate(d.ctx, n, p)
		if !exists(d.cache(n, test.ext)) || test.ext == ".mp4" && !exists(d.cache(n, ".thumb.jpg")) {
			t.Fatalf("no preview for %q", test.name)
		}
	}
}

func TestRebuildPreviewFromRemoteCache(t *testing.T) {
	if _, err := exec.LookPath(ffmpeg.Path()); err != nil {
		t.Skip("install FFmpeg to test audio and video previews")
	}
	d := localDrive(t)
	for _, sample := range []struct{ name, input, typ string }{
		{"sound.wav", "anullsrc=r=44100:cl=mono", "audio/mp4"},
		{"video.mkv", "color=c=yellow:s=320x180:r=8", "video/mp4"},
	} {
		t.Run(sample.name, func(t *testing.T) {
			n := Node{ID: ID(), Parent: "me", Name: sample.name, Original: sample.name, FileID: ID(), Recalled: true}
			p := filepath.Join(t.TempDir(), sample.name)
			if out, e := exec.Command(ffmpeg.Path(), "-loglevel", "error", "-f", "lavfi", "-i", sample.input, "-t", "1", p).CombinedOutput(); e != nil {
				t.Fatalf("%s: %v", out, e)
			}
			check(t, copyFile(d.ctx, p, d.cache(n, ".raw"), nil))
			d.mu.Lock()
			e := d.commit(n)
			d.mu.Unlock()
			check(t, e)
			result := must(t, d, "preview", Request{ID: n.ID})
			if result["Variant"] != "clip" {
				t.Fatalf("failed to regenerate %v", result)
			}
			if sample.typ == "video/mp4" && !exists(d.cache(n, ".thumb.jpg")) {
				t.Fatal("no video thumbnail")
			}
			req := httptest.NewRequest("GET", "/media?id="+n.ID+"&v=clip", nil)
			req.Header.Set("Range", "bytes=0-63")
			rec := httptest.NewRecorder()
			d.ServeMedia(rec, req)
			if rec.Code != 206 || rec.Body.Len() != 64 || rec.Header().Get("Content-Type") != sample.typ {
				t.Fatal(rec.Code, rec.Body.Len(), rec.Header())
			}
		})
	}
}

func TestRawMediaTypes(t *testing.T) {
	for ext, want := range map[string]string{".MP3": "audio/mpeg", ".M4A": "audio/mp4", ".m4v": "video/mp4", ".MOV": "video/quicktime", ".jpeg": "image/jpeg", ".webm": "video/webm"} {
		if got := rawMediaType(kind("example"+ext), ext); got != want {
			t.Errorf("got %s for %s", got, ext)
		}
	}
}
