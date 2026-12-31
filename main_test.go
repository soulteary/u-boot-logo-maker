package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/bmp"
)

func TestLogoSize(t *testing.T) {
	prev := os.Args
	t.Cleanup(func() { os.Args = prev })
	for _, tc := range []struct {
		name               string
		w, h, wantW, wantH int
	}{
		{"wide", 800, 200, 640, 160},
		{"portrait", 100, 200, 160, 320},
		{"square", 96, 96, 320, 320},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src := filepath.Join(dir, "logo.PNG")
			f, err := os.Create(src)
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, tc.w, tc.h))); err != nil {
				t.Fatal(err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
			os.Args = []string{"u-boot-logo-maker", src}
			main()
			out, err := os.Open(filepath.Join(dir, "bootup.bmp"))
			if err != nil {
				t.Fatal(err)
			}
			defer out.Close()
			got, err := bmp.Decode(out)
			if err != nil {
				t.Fatal(err)
			}
			if got.Bounds().Size() != image.Pt(tc.wantW, tc.wantH) {
				t.Errorf("got %v, want %dx%d", got.Bounds(), tc.wantW, tc.wantH)
			}
		})
	}
}
