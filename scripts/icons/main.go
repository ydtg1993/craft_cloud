// Command icons wraps the original CraftCloud PNGs in native desktop resources.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/png"
	"log"
	"os"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func readPNG(path string, size int) []byte {
	data, err := os.ReadFile(path)
	check(err)
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	check(err)
	if cfg.Width != size || cfg.Height != size {
		log.Fatalf("%s must be %dx%d", path, size, size)
	}
	return data
}

func main() {
	if len(os.Args) != 5 {
		log.Fatal("usage: icons windows|darwin arch output version")
	}
	small := readPNG("frontend/public/cc.png", 256)
	var out bytes.Buffer
	switch os.Args[1] {
	case "windows":
		img, err := png.Decode(bytes.NewReader(small))
		check(err)
		ico, err := winres.NewIconFromResizedImage(img, []int{256, 128, 64, 48, 40, 32, 24, 20, 16})
		check(err)
		var rs winres.ResourceSet
		var vi version.Info
		vi.Set(0, version.ProductName, "CraftCloud")
		vi.Set(0, version.FileDescription, "CraftCloud")
		vi.Set(0, version.OriginalFilename, "CraftCloud.exe")
		vi.SetFileVersion(os.Args[4])
		vi.SetProductVersion(os.Args[4])
		rs.SetVersionInfo(vi)
		var setupIcon bytes.Buffer
		check(ico.SaveICO(&setupIcon))
		check(os.WriteFile("bin/CraftCloud.ico", setupIcon.Bytes(), 0644))
		// Wails loads the main window icon from group 3.
		check(rs.SetIcon(winres.RT_ICON, ico))
		check(rs.WriteObject(&out, winres.Arch(os.Args[2])))
	case "darwin":
		// ICNS stores PNG chunks with big-endian lengths including each header.
		out.WriteString("icns")
		out.Write(make([]byte, 4))
		for i, data := range [][]byte{small, readPNG("resources/cc512.png", 512), readPNG("resources/cc1024.png", 1024)} {
			fmt.Fprintf(&out, "ic%02d", 8+i)
			check(binary.Write(&out, binary.BigEndian, uint32(len(data)+8)))
			out.Write(data)
		}
		binary.BigEndian.PutUint32(out.Bytes()[4:8], uint32(out.Len()))
	default:
		log.Fatal("unknown platform")
	}
	check(os.WriteFile(os.Args[3], out.Bytes(), 0644))
}
