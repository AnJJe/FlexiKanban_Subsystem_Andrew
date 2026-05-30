package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/flexi-kanban/chat-service/internal/domain"
)

func TestComputeAttachmentModerationHash_UsesModerationSanitizedDHash(t *testing.T) {
	t.Parallel()

	img := buildAttachmentModerationTestImage(true)
	expected := "dhash:" + encodeAttachmentTestHash(referenceSanitizedAttachmentDHash(t, img))
	legacy := "dhash:" + encodeAttachmentTestHash(referenceLegacyAttachmentDHash(t, img))
	if expected == legacy {
		t.Fatal("test fixture must produce different sanitized and legacy hashes")
	}

	path := writeAttachmentModerationImage(t, img)
	hash, err := ComputeAttachmentModerationHash(path, domain.AttachmentKindImage, "image/png")
	if err != nil {
		t.Fatalf("ComputeAttachmentModerationHash error: %v", err)
	}
	if hash != expected {
		t.Fatalf("expected moderation hash %q, got %q", expected, hash)
	}
}

func buildAttachmentModerationTestImage(addNoise bool) image.Image {
	const size = 192
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			gray := uint8((x + y) % 256)
			img.Set(x, y, color.RGBA{R: gray, G: gray, B: gray, A: 255})
		}
	}

	for y := 48; y < 144; y++ {
		for x := 52; x < 140; x++ {
			img.Set(x, y, color.RGBA{R: 220, G: 40, B: 40, A: 255})
		}
	}

	if addNoise {
		for x := 0; x < size; x += 2 {
			y := (x*37 + 11) % size
			img.Set(x, y, color.RGBA{R: 15, G: 240, B: 140, A: 255})
		}
	}

	return img
}

func writeAttachmentModerationImage(t *testing.T, img image.Image) string {
	t.Helper()

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode error: %v", err)
	}
	path := filepath.Join(t.TempDir(), "attachment.png")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("os.WriteFile error: %v", err)
	}
	return path
}

func referenceSanitizedAttachmentDHash(t *testing.T, img image.Image) uint64 {
	t.Helper()

	sanitized := referenceSanitizeAttachmentImage(t, img)
	return referenceAttachmentDHashFromImage(t, sanitized)
}

func referenceLegacyAttachmentDHash(t *testing.T, img image.Image) uint64 {
	t.Helper()
	return referenceAttachmentDHashFromImage(t, img)
}

func referenceSanitizeAttachmentImage(t *testing.T, img image.Image) *image.Gray {
	t.Helper()

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		t.Fatal("invalid image bounds")
	}

	const (
		targetW = 48
		targetH = 48
	)

	gray := image.NewGray(image.Rect(0, 0, targetW, targetH))
	for y := 0; y < targetH; y++ {
		sy := bounds.Min.Y + (y*height)/targetH
		if sy >= bounds.Max.Y {
			sy = bounds.Max.Y - 1
		}
		for x := 0; x < targetW; x++ {
			sx := bounds.Min.X + (x*width)/targetW
			if sx >= bounds.Max.X {
				sx = bounds.Max.X - 1
			}
			gray.SetGray(x, y, color.GrayModel.Convert(img.At(sx, sy)).(color.Gray))
		}
	}

	referencePixelateAttachmentGray(gray, 4)
	referenceQuantizeAttachmentGray(gray, 16)
	referenceBlurAttachmentGray(gray)
	return gray
}

func referenceAttachmentDHashFromImage(t *testing.T, img image.Image) uint64 {
	t.Helper()

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		t.Fatal("invalid image bounds")
	}

	const (
		gridW = 9
		gridH = 8
	)

	pixels := make([]uint8, 0, gridW*gridH)
	for y := 0; y < gridH; y++ {
		sy := bounds.Min.Y + (y*height)/gridH
		if sy >= bounds.Max.Y {
			sy = bounds.Max.Y - 1
		}
		for x := 0; x < gridW; x++ {
			sx := bounds.Min.X + (x*width)/gridW
			if sx >= bounds.Max.X {
				sx = bounds.Max.X - 1
			}
			pixels = append(pixels, color.GrayModel.Convert(img.At(sx, sy)).(color.Gray).Y)
		}
	}

	var hash uint64
	bit := 63
	for y := 0; y < gridH; y++ {
		row := pixels[y*gridW : (y+1)*gridW]
		for x := 0; x < gridW-1; x++ {
			if row[x] > row[x+1] {
				hash |= 1 << uint(bit)
			}
			bit--
		}
	}
	return hash
}

func referencePixelateAttachmentGray(img *image.Gray, block int) {
	if img == nil || block <= 1 {
		return
	}
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	for by := 0; by < height; by += block {
		for bx := 0; bx < width; bx += block {
			sum := 0
			count := 0
			maxY := minAttachmentReferenceInt(by+block, height)
			maxX := minAttachmentReferenceInt(bx+block, width)
			for y := by; y < maxY; y++ {
				for x := bx; x < maxX; x++ {
					sum += int(img.GrayAt(x, y).Y)
					count++
				}
			}
			if count == 0 {
				continue
			}
			avg := uint8(sum / count)
			for y := by; y < maxY; y++ {
				for x := bx; x < maxX; x++ {
					img.SetGray(x, y, color.Gray{Y: avg})
				}
			}
		}
	}
}

func referenceQuantizeAttachmentGray(img *image.Gray, levels int) {
	if img == nil || levels < 2 {
		return
	}
	step := 256 / levels
	if step < 1 {
		step = 1
	}
	for i := range img.Pix {
		value := int(img.Pix[i])
		bucket := value / step
		quantized := bucket*step + step/2
		if quantized > 255 {
			quantized = 255
		}
		img.Pix[i] = uint8(quantized)
	}
}

func referenceBlurAttachmentGray(img *image.Gray) {
	if img == nil {
		return
	}
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width == 0 || height == 0 {
		return
	}

	out := make([]uint8, len(img.Pix))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			sum := 0
			count := 0
			for ny := maxAttachmentReferenceInt(0, y-1); ny <= minAttachmentReferenceInt(height-1, y+1); ny++ {
				for nx := maxAttachmentReferenceInt(0, x-1); nx <= minAttachmentReferenceInt(width-1, x+1); nx++ {
					sum += int(img.GrayAt(nx, ny).Y)
					count++
				}
			}
			out[img.PixOffset(x, y)] = uint8(sum / count)
		}
	}
	copy(img.Pix, out)
}

func minAttachmentReferenceInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxAttachmentReferenceInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func encodeAttachmentTestHash(hash uint64) string {
	return encodeUint64Hex(hash)
}
