package app

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"strings"

	"github.com/flexi-kanban/chat-service/internal/domain"
)

func ComputeAttachmentModerationHash(path string, kind domain.AttachmentKind, contentType string) (string, error) {
	if kind != domain.AttachmentKindImage || !strings.HasPrefix(strings.ToLower(strings.TrimSpace(contentType)), "image/") {
		return "", nil
	}
	hash, err := computeAttachmentDHashFromFile(path)
	if err == nil {
		return "dhash:" + hash, nil
	}
	shaValue, shaErr := computeAttachmentSHA256(path)
	if shaErr != nil {
		return "", shaErr
	}
	return "sha256:" + shaValue, nil
}

func computeAttachmentSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func computeAttachmentDHashFromFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return "", err
	}
	return computeAttachmentDHash(img)
}

func computeAttachmentDHash(img image.Image) (string, error) {
	sanitized, err := sanitizeAttachmentForModeration(img)
	if err != nil {
		return "", err
	}
	hash, err := computeAttachmentDHashFromImage(sanitized)
	if err != nil {
		return "", err
	}
	return encodeUint64Hex(hash), nil
}

// Keep preprocessing aligned with moderation-service/admin uploads so the same
// image yields the same perceptual hash across moderation entry points.
func sanitizeAttachmentForModeration(img image.Image) (*image.Gray, error) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, domain.ErrInvalidMessage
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

	pixelateAttachmentGray(gray, 4)
	quantizeAttachmentGray(gray, 16)
	blurAttachmentGray(gray)
	return gray, nil
}

func computeAttachmentDHashFromImage(img image.Image) (uint64, error) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return 0, domain.ErrInvalidMessage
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
	return hash, nil
}

func pixelateAttachmentGray(img *image.Gray, block int) {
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
			maxY := minAttachmentInt(by+block, height)
			maxX := minAttachmentInt(bx+block, width)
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

func quantizeAttachmentGray(img *image.Gray, levels int) {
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

func blurAttachmentGray(img *image.Gray) {
	if img == nil {
		return
	}
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width == 0 || height == 0 {
		return
	}

	src := image.NewGray(bounds)
	draw.Draw(src, bounds, img, bounds.Min, draw.Src)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			sum := 0
			count := 0
			for ny := maxAttachmentInt(0, y-1); ny <= minAttachmentInt(height-1, y+1); ny++ {
				for nx := maxAttachmentInt(0, x-1); nx <= minAttachmentInt(width-1, x+1); nx++ {
					sum += int(src.GrayAt(nx, ny).Y)
					count++
				}
			}
			img.SetGray(x, y, color.Gray{Y: uint8(sum / count)})
		}
	}
}

func minAttachmentInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxAttachmentInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func encodeUint64Hex(v uint64) string {
	buf := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		buf[i] = byte(v & 0xff)
		v >>= 8
	}
	return hex.EncodeToString(buf)
}
