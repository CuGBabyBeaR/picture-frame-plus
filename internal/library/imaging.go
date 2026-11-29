package library

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif" // register decoders for DecodeConfig/Decode
	"image/jpeg"
	_ "image/png" // register decoders for DecodeConfig/Decode
	"io"
	"math"
)

// DownscaleConfig bounds what one synced image may keep, both on disk and in
// memory. A frame renders at most 720p, so shipping a 12MP original to a
// 512MB single-core board only buys decode time.
type DownscaleConfig struct {
	// MaxEdge is the target long edge in pixels; 0 disables rewriting.
	MaxEdge int
	// MaxPixels refuses to decode anything larger; 0 means DefaultMaxPixels.
	MaxPixels int64
}

const (
	// DefaultMaxPixels is the decode guard: a 4000x3000 JPEG decodes to an
	// 18MB YCbCr image and is scaled on those planes directly, so this is the
	// largest allocation a 512MB board should ever attempt for one photo.
	DefaultMaxPixels = 12_000_000
	// downscaleQuality keeps files small without visible artefacts at 720p.
	downscaleQuality = 82
)

// SkipReason explains why Downscale returned its input untouched.
type SkipReason string

const (
	// SkipNone means the image was rewritten.
	SkipNone SkipReason = ""
	// SkipDisabled means MaxEdge was 0.
	SkipDisabled SkipReason = "downscale-disabled"
	// SkipSmall means the image already fits within MaxEdge.
	SkipSmall SkipReason = "already-within-max-edge"
	// SkipPixelGuard means the image is above MaxPixels and was kept as-is
	// rather than decoded, which would risk the OOM the guard exists to avoid.
	SkipPixelGuard SkipReason = "over-pixel-limit"
)

// Downscale rewrites src into a JPEG whose long edge is at most cfg.MaxEdge.
//
// It reads only the header first: an image above cfg.MaxPixels is returned
// untouched (SkipPixelGuard) so its RGBA buffer never lands in memory, and one
// that already fits is returned byte-for-byte (SkipSmall) so EXIF, colour
// profile and re-encode loss are not paid for nothing.
//
// A JPEG carrying an EXIF orientation is rotated/flipped before encoding, so
// the result renders upright without the metadata that was just dropped.
func Downscale(src io.Reader, cfg DownscaleConfig) ([]byte, SkipReason, error) {
	data, err := io.ReadAll(src)
	if err != nil {
		return nil, SkipNone, fmt.Errorf("read image: %w", err)
	}
	return DownscaleBytes(data, cfg)
}

// DownscaleBytes is Downscale for callers that already hold the file in memory
// (the syncer reads it to enforce the per-asset byte cap anyway).
func DownscaleBytes(data []byte, cfg DownscaleConfig) ([]byte, SkipReason, error) {
	if cfg.MaxEdge <= 0 {
		return data, SkipDisabled, nil
	}
	w, h, format, err := HeaderDimensions(data)
	if err != nil {
		return nil, SkipNone, err
	}
	maxPixels := cfg.MaxPixels
	if maxPixels <= 0 {
		maxPixels = DefaultMaxPixels
	}
	if int64(w)*int64(h) > maxPixels {
		return data, SkipPixelGuard, nil
	}
	if max(w, h) <= cfg.MaxEdge {
		return data, SkipSmall, nil
	}

	orientation := 1
	if format == "jpeg" {
		orientation = exifOrientation(data)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, SkipNone, fmt.Errorf("decode image: %w", err)
	}
	// Scale first, rotate second: the rotation then runs on a <=MaxEdge canvas
	// instead of allocating another full-size RGBA buffer at 12MP.
	img = resizeLongEdge(img, cfg.MaxEdge)
	if orientation > 1 {
		img = orientImage(img, orientation)
	}

	var buf bytes.Buffer
	buf.Grow(1 << 16)
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: downscaleQuality}); err != nil {
		return nil, SkipNone, fmt.Errorf("encode jpeg: %w", err)
	}
	return buf.Bytes(), SkipNone, nil
}

// HeaderDimensions reads an image's pixel size without decoding its pixels.
func HeaderDimensions(data []byte) (w, h int, format string, err error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0, "", fmt.Errorf("decode config: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0, "", errors.New("image has no usable dimensions")
	}
	return cfg.Width, cfg.Height, format, nil
}

// resizeLongEdge scales img down so its longer side is exactly maxEdge, keeping
// the aspect ratio. Images that already fit are never enlarged.
//
// The scale runs on the decoded planes themselves (YCbCr for JPEG, Gray for
// greyscale PNG) so no 4-byte-per-pixel RGBA copy of the full-size photo is
// ever materialised: that buffer is what made a 12MP decode cost ~46MB on top
// of the ~18MB the decoder already returned.
func resizeLongEdge(img image.Image, maxEdge int) image.Image {
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if max(sw, sh) <= maxEdge {
		return img
	}
	scale := float64(maxEdge) / float64(max(sw, sh))
	tw := max(1, int(math.Round(float64(sw)*scale)))
	th := max(1, int(math.Round(float64(sh)*scale)))
	switch src := img.(type) {
	case *image.YCbCr:
		// Only a zero-origin plane set maps one-to-one onto Pix offsets.
		if src.Rect.Min == (image.Point{}) {
			return resizeYCbCrBox(src, tw, th)
		}
	case *image.Gray:
		if src.Rect.Min == (image.Point{}) {
			return resizeGrayBox(src, tw, th)
		}
	}
	return resizeBox(toRGBA(img), tw, th)
}

// resizeYCbCrBox box-averages each plane of a YCbCr image. Chroma planes are
// computed at their own (subsampled) resolution so the output keeps the source
// ratio and can be handed straight to jpeg.Encode without a colour conversion.
func resizeYCbCrBox(src *image.YCbCr, tw, th int) *image.YCbCr {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	dst := image.NewYCbCr(image.Rect(0, 0, tw, th), src.SubsampleRatio)
	boxAverage(src.Y, src.YStride, sw, sh, dst.Y, dst.YStride, tw, th)
	cw, ch := chromaSize(sw, sh, src.SubsampleRatio)
	tcw, tch := chromaSize(tw, th, dst.SubsampleRatio)
	boxAverage(src.Cb, src.CStride, cw, ch, dst.Cb, dst.CStride, tcw, tch)
	boxAverage(src.Cr, src.CStride, cw, ch, dst.Cr, dst.CStride, tcw, tch)
	return dst
}

// resizeGrayBox is resizeYCbCrBox for single-plane greyscale images.
func resizeGrayBox(src *image.Gray, tw, th int) *image.Gray {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	dst := image.NewGray(image.Rect(0, 0, tw, th))
	boxAverage(src.Pix, src.Stride, sw, sh, dst.Pix, dst.Stride, tw, th)
	return dst
}

// chromaSize returns the dimensions of one chroma plane for a subsample ratio;
// Go rounds partial blocks up, hence the +1 before halving.
func chromaSize(w, h int, ratio image.YCbCrSubsampleRatio) (int, int) {
	switch ratio {
	case image.YCbCrSubsampleRatio422:
		return (w + 1) / 2, h
	case image.YCbCrSubsampleRatio420:
		return (w + 1) / 2, (h + 1) / 2
	case image.YCbCrSubsampleRatio440:
		return w, (h + 1) / 2
	case image.YCbCrSubsampleRatio411:
		return (w + 3) / 4, h
	case image.YCbCrSubsampleRatio410:
		return (w + 3) / 4, (h + 1) / 2
	}
	return w, h
}

// boxAverage fills dst (tw×th) with the mean of the source block each target
// pixel covers. Byte-granular so it serves luma, chroma and grey alike.
func boxAverage(src []byte, srcStride, sw, sh int, dst []byte, dstStride, tw, th int) {
	for y := range th {
		y0, y1 := y*sh/th, (y+1)*sh/th
		if y1 <= y0 {
			y1 = y0 + 1
		}
		if y1 > sh {
			y1 = sh
		}
		rows := uint32(y1 - y0)
		for x := range tw {
			x0, x1 := x*sw/tw, (x+1)*sw/tw
			if x1 <= x0 {
				x1 = x0 + 1
			}
			if x1 > sw {
				x1 = sw
			}
			cols := uint32(x1 - x0)
			var sum uint32
			for sy := y0; sy < y1; sy++ {
				off := sy*srcStride + x0
				for sx := x0; sx < x1; sx++ {
					sum += uint32(src[off])
					off++
				}
			}
			dst[y*dstStride+x] = uint8(sum / (rows * cols))
		}
	}
}

// toRGBA returns src as RGBA without copying when it already is one.
func toRGBA(src image.Image) *image.RGBA {
	if rgba, ok := src.(*image.RGBA); ok && rgba.Stride == rgba.Rect.Dx()*4 {
		return rgba
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

// resizeBox averages every source pixel a destination pixel covers. A box
// filter is the cheapest way to avoid the aliasing a nearest-neighbour shrink
// would show on photos, and it touches each source pixel exactly once.
func resizeBox(src *image.RGBA, tw, th int) *image.RGBA {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	for y := range th {
		y0, y1 := y*sh/th, (y+1)*sh/th
		if y1 <= y0 {
			y1 = y0 + 1
		}
		rows := uint32(y1 - y0)
		for x := range tw {
			x0, x1 := x*sw/tw, (x+1)*sw/tw
			if x1 <= x0 {
				x1 = x0 + 1
			}
			cols := uint32(x1 - x0)
			var r, g, b, a uint32
			for sy := y0; sy < y1; sy++ {
				off := sy*src.Stride + x0*4
				for sx := x0; sx < x1; sx++ {
					r += uint32(src.Pix[off])
					g += uint32(src.Pix[off+1])
					b += uint32(src.Pix[off+2])
					a += uint32(src.Pix[off+3])
					off += 4
				}
			}
			n := rows * cols
			o := y*dst.Stride + x*4
			dst.Pix[o] = uint8(r / n)
			dst.Pix[o+1] = uint8(g / n)
			dst.Pix[o+2] = uint8(b / n)
			dst.Pix[o+3] = uint8(a / n)
		}
	}
	return dst
}

// orientImage applies an EXIF orientation (1-8) to the pixels. Re-encoding drops
// EXIF, so a camera-rotated photo must come out upright by pixels alone.
func orientImage(img image.Image, orientation int) image.Image {
	if orientation <= 1 || orientation > 8 {
		return img
	}
	src := toRGBA(img)
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	// 5-8 swap the axes (a quarter/half turn across the diagonal).
	swap := orientation >= 5
	dw, dh := sw, sh
	if swap {
		dw, dh = sh, sw
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := range dh {
		for x := range dw {
			// Map the destination pixel back to its source coordinate.
			var sx, sy int
			switch orientation {
			case 2: // mirrored horizontally
				sx, sy = sw-1-x, y
			case 3: // rotated 180°
				sx, sy = sw-1-x, sh-1-y
			case 4: // mirrored vertically
				sx, sy = x, sh-1-y
			case 5: // transposed
				sx, sy = y, x
			case 6: // rotated 90° clockwise
				sx, sy = y, sh-1-x
			case 7: // transversed
				sx, sy = sw-1-y, sh-1-x
			case 8: // rotated 90° counter-clockwise
				sx, sy = sw-1-y, x
			}
			si := sy*src.Stride + sx*4
			di := y*dst.Stride + x*4
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
	return dst
}

// exifOrientation returns the EXIF orientation tag of a JPEG (1-8), or 1 when
// it carries none. Only the leading APPn segments are scanned, so a crafted file
// cannot make this walk the whole payload.
func exifOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	for i := 2; i+4 <= len(data); {
		if data[i] != 0xFF {
			return 1
		}
		marker := data[i+1]
		switch {
		case marker == 0xFF: // fill byte
			i++
			continue
		case marker == 0xD8, marker == 0x01, marker >= 0xD0 && marker <= 0xD7: // no payload
			i += 2
			continue
		case marker == 0xDA, marker == 0xD9: // start of scan / end of image
			return 1
		}
		segLen := int(binary.BigEndian.Uint16(data[i+2:]))
		if segLen < 2 || i+2+segLen > len(data) {
			return 1
		}
		if marker == 0xE1 {
			if o := tiffOrientation(data[i+4 : i+2+segLen]); o != 0 {
				return o
			}
		}
		i += 2 + segLen
	}
	return 1
}

// tiffOrientation reads tag 0x0112 from the first IFD of an APP1 "Exif" payload.
// Returns 0 when the payload is not Exif or has no usable orientation.
func tiffOrientation(b []byte) int {
	const exifHeader = "Exif\x00\x00"
	if len(b) < len(exifHeader)+8 || string(b[:len(exifHeader)]) != exifHeader {
		return 0
	}
	t := b[len(exifHeader):]
	var order binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0
	}
	if order.Uint16(t[2:]) != 42 { // TIFF magic
		return 0
	}
	ifd := int(order.Uint32(t[4:]))
	if ifd < 8 || ifd+2 > len(t) {
		return 0
	}
	entries := int(order.Uint16(t[ifd:]))
	for e := range entries {
		p := ifd + 2 + e*12
		if p+12 > len(t) {
			return 0
		}
		if order.Uint16(t[p:]) != 0x0112 {
			continue
		}
		const typeShort, countOne = 3, 1
		if order.Uint16(t[p+2:]) != typeShort || order.Uint32(t[p+4:]) != countOne {
			return 0
		}
		if v := int(order.Uint16(t[p+8:])); v >= 1 && v <= 8 {
			return v
		}
		return 0
	}
	return 0
}
