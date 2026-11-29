package library_test

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"github.com/MateEke/picture-frame/internal/library"
)

func encodeJPEG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

// halves returns a w×h image whose left half is red and right half blue, used
// to check that an EXIF rotation actually moved pixels, not just dimensions.
func halves(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{R: 255, A: 255}
			if x >= w/2 {
				c = color.RGBA{B: 255, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// withOrientation inserts an APP1 Exif segment carrying only the orientation tag.
func withOrientation(t *testing.T, jpg []byte, orientation uint16) []byte {
	t.Helper()
	tiff := []byte{
		'I', 'I', 0x2A, 0x00, 0x08, 0x00, 0x00, 0x00, // little-endian TIFF header, IFD0 at 8
		0x01, 0x00, // one entry
		0x12, 0x01, // tag 0x0112 = Orientation
		0x03, 0x00, // type 3 = SHORT
		0x01, 0x00, 0x00, 0x00, // count 1
		byte(orientation), byte(orientation >> 8), 0x00, 0x00, // value, left-padded
		0x00, 0x00, 0x00, 0x00, // no next IFD
	}
	payload := append([]byte("Exif\x00\x00"), tiff...)
	seg := []byte{0xFF, 0xE1, 0x00, 0x00}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(payload)+2))

	out := make([]byte, 0, len(jpg)+len(seg)+len(payload))
	out = append(out, jpg[:2]...) // SOI
	out = append(out, seg...)
	out = append(out, payload...)
	return append(out, jpg[2:]...)
}

func decodeSize(t *testing.T, data []byte) (w, h int) {
	t.Helper()
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode config: %v", err)
	}
	return cfg.Width, cfg.Height
}

func TestDownscaleKeepsImagesThatAlreadyFit(t *testing.T) {
	in := encodeJPEG(t, halves(800, 600))
	out, reason, err := library.Downscale(bytes.NewReader(in), library.DownscaleConfig{MaxEdge: 1280})
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	if reason != library.SkipSmall {
		t.Errorf("reason = %q, want %q", reason, library.SkipSmall)
	}
	if !bytes.Equal(out, in) {
		t.Error("a small image must be returned byte-for-byte")
	}
}

func TestDownscaleDisabledKeepsBytes(t *testing.T) {
	in := encodeJPEG(t, halves(4000, 3000))
	out, reason, err := library.Downscale(bytes.NewReader(in), library.DownscaleConfig{MaxEdge: 0})
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	if reason != library.SkipDisabled {
		t.Errorf("reason = %q, want %q", reason, library.SkipDisabled)
	}
	if !bytes.Equal(out, in) {
		t.Error("MaxEdge 0 must not rewrite the image")
	}
}

func TestDownscaleShrinksToLongEdge(t *testing.T) {
	in := encodeJPEG(t, halves(3000, 2000))
	out, reason, err := library.Downscale(bytes.NewReader(in), library.DownscaleConfig{MaxEdge: 1280})
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	if reason != library.SkipNone {
		t.Fatalf("reason = %q, want a rewrite", reason)
	}
	w, h := decodeSize(t, out)
	if w != 1280 {
		t.Errorf("width = %d, want the 1280 long edge", w)
	}
	if h != 853 {
		t.Errorf("height = %d, want 853 (aspect preserved)", h)
	}
	if len(out) >= len(in) {
		t.Errorf("rewritten size %d not smaller than original %d", len(out), len(in))
	}
}

func TestDownscalePortraitKeepsAspect(t *testing.T) {
	in := encodeJPEG(t, halves(2000, 3000))
	out, _, err := library.Downscale(bytes.NewReader(in), library.DownscaleConfig{MaxEdge: 1280})
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	w, h := decodeSize(t, out)
	if h != 1280 || w != 853 {
		t.Errorf("portrait downscaled to %dx%d, want 853x1280", w, h)
	}
}

func TestDownscaleSkipsAbovePixelGuard(t *testing.T) {
	in := encodeJPEG(t, halves(200, 100))
	out, reason, err := library.Downscale(bytes.NewReader(in), library.DownscaleConfig{MaxEdge: 50, MaxPixels: 1000})
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	if reason != library.SkipPixelGuard {
		t.Errorf("reason = %q, want %q", reason, library.SkipPixelGuard)
	}
	if !bytes.Equal(out, in) {
		t.Error("an image above the pixel guard must be kept untouched")
	}
}

func TestDownscaleAppliesExifOrientation(t *testing.T) {
	base := encodeJPEG(t, halves(200, 100))
	in := withOrientation(t, base, 6) // rotate 90° clockwise
	out, reason, err := library.Downscale(bytes.NewReader(in), library.DownscaleConfig{MaxEdge: 150})
	if err != nil {
		t.Fatalf("Downscale: %v", err)
	}
	if reason != library.SkipNone {
		t.Fatalf("reason = %q, want a rewrite", reason)
	}
	w, h := decodeSize(t, out)
	if w != 75 || h != 150 {
		t.Fatalf("rotated output = %dx%d, want 75x150 (portrait, long edge 150)", w, h)
	}
	// Rotating the red-left/blue-right source clockwise puts red on top.
	img, _, err := image.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("decode output: %v", err)
	}
	if r, _, _, _ := img.At(w/2, h/4).RGBA(); r < 0x8000 {
		t.Error("top of a 90°-clockwise rotated image should be the source's left (red) half")
	}
	if _, _, b, _ := img.At(w/2, h*3/4).RGBA(); b < 0x8000 {
		t.Error("bottom of a 90°-clockwise rotated image should be the source's right (blue) half")
	}
}

func TestDownscaleRejectsNonImage(t *testing.T) {
	if _, _, err := library.Downscale(bytes.NewReader([]byte("img:not-an-image")), library.DownscaleConfig{MaxEdge: 1280}); err == nil {
		t.Error("expected an error for a payload that is not an image")
	}
}

func TestHeaderDimensions(t *testing.T) {
	w, h, format, err := library.HeaderDimensions(encodeJPEG(t, halves(320, 200)))
	if err != nil {
		t.Fatalf("HeaderDimensions: %v", err)
	}
	if w != 320 || h != 200 || format != "jpeg" {
		t.Errorf("got %dx%d %s, want 320x200 jpeg", w, h, format)
	}
}
