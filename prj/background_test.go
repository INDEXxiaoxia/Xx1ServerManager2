package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"testing"
)

func TestBackgroundPreviewDimensions(t *testing.T) {
	for _, tc := range []struct{ w, h, wantW, wantH int }{{32, 16, 32, 16}, {4096, 2160, 1920, 1012}, {64, 4096, 30, 1920}, {1, 4096, 1, 1920}} {
		var in bytes.Buffer
		if err := png.Encode(&in, image.NewGray(image.Rect(0, 0, tc.w, tc.h))); err != nil {
			t.Fatal(err)
		}
		preview, err := backgroundPreview("test.png", bytes.NewReader(in.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := base64.StdEncoding.DecodeString(preview.Data)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(raw))
		if err != nil || cfg.Width != tc.wantW || cfg.Height != tc.wantH {
			t.Fatalf("unexpected preview: %+v %v", cfg, err)
		}
	}
}

func TestBackgroundPreviewRejectsOversizedHeader(t *testing.T) {
	// DecodeConfig accepts the dimensions before any pixel buffer is allocated.
	in := image.NewGray(image.Rect(0, 0, 16385, 1))
	var buf bytes.Buffer
	if err := png.Encode(&buf, in); err != nil {
		t.Fatal(err)
	}
	if _, err := backgroundPreview("wide.png", bytes.NewReader(buf.Bytes())); err == nil {
		t.Fatal("accepted oversized input")
	}
	if _, err := backgroundPreview("bad.jpg", bytes.NewReader([]byte("broken"))); err == nil {
		t.Fatal("accepted invalid input")
	}
}

func TestBackgroundWebP(t *testing.T) {
	f, err := os.Open("frontend/src/assets/moe/idle.webp")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err = backgroundPreview("idle.webp", f); err != nil {
		t.Fatal(err)
	}
}

func TestWidgetPreviewPreservesAlphaAndBounds(t *testing.T) {
	for _, dims := range [][2]int{{2048, 1024}, {1, 640}, {80, 80}} {
		var buf bytes.Buffer
		if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, dims[0], dims[1]))); err != nil {
			t.Fatal(err)
		}
		preview, err := widgetPreview("transparent.png", bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := base64.StdEncoding.DecodeString(preview.Data)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		_, _, _, alpha := img.At(0, 0).RGBA()
		longest := max(dims[0], dims[1])
		if img.Bounds().Dx() != max(1, dims[0]*192/longest) || img.Bounds().Dy() != max(1, dims[1]*192/longest) || alpha != 0 {
			t.Fatalf("unexpected thumbnail %v alpha=%d", img.Bounds(), alpha)
		}
	}
	var tooWide bytes.Buffer
	if err := png.Encode(&tooWide, image.NewGray(image.Rect(0, 0, 16385, 1))); err != nil {
		t.Fatal(err)
	}
	if _, err := widgetPreview("wide.png", bytes.NewReader(tooWide.Bytes())); err == nil {
		t.Fatal("accepted oversize")
	}
	if _, err := widgetPreview("bad.png", bytes.NewReader([]byte("broken"))); err == nil {
		t.Fatal("accepted corrupt data")
	}
}
