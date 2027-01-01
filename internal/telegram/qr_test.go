package telegram

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"strings"
	"testing"

	"github.com/gotd/td/telegram/auth/qrlogin"
	"rsc.io/qr"
)

func TestLoginQRScaleAndBorder(t *testing.T) {
	token := qrlogin.NewToken(bytes.Repeat([]byte{42}, 32), 0)
	uri, err := loginQR(token)
	if err != nil {
		t.Fatal(err)
	}
	payload, ok := strings.CutPrefix(uri, "data:image/png;base64,")
	if !ok {
		t.Fatal("missing PNG data URI")
	}
	img, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(payload)))
	if err != nil {
		t.Fatal(err)
	}
	code, err := qr.Encode(token.URL(), qr.M)
	if err != nil {
		t.Fatal(err)
	}
	// Every module must be scaled, with four white modules on each edge.
	side := (code.Size + 8) * code.Scale
	if img.Bounds().Dx() != side || img.Bounds().Dy() != side {
		t.Fatalf("unexpected QR size %v", img.Bounds())
	}
	for y := range side {
		for x := range side {
			r, _, _, _ := img.At(x, y).RGBA()
			if (r == 0) != code.Black(x/code.Scale-4, y/code.Scale-4) {
				t.Fatalf("incorrect QR module or border at pixel %d,%d", x, y)
			}
		}
	}
}
