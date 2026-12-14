package pipeline

import (
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math/bits"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	hashCols       = 9
	hashRows       = 8
	hashSamples    = 12
	SameImageLimit = 10
)

// IsStillImage reports whether a clip file is a picture rather than a video.
func IsStillImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg", ".png", ".gif":
		return true
	}
	return false
}

// ErrNotPicture means a clip file holds neither a picture nor a video, for
// example a web page saved in place of an image.
var ErrNotPicture = errors.New("not a picture or video")

// ImageHash returns a 64-bit difference hash of a picture, or of the opening
// frame of a video: it shrinks the frame to 9x8 grey cells and records whether
// each cell is brighter than the one to its right. Resized, re-compressed or
// lightly edited copies of the same picture give hashes only a few bits apart.
func ImageHash(path string) (uint64, error) {
	if _, err := os.Stat(path); err != nil {
		return 0, err
	}
	if IsStillImage(path) {
		if hash, err := decodeHash(path); err == nil {
			return hash, nil
		}
	}
	return ffmpegHash(path)
}

func decodeHash(path string) (uint64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return 0, err
	}
	return hashImage(img), nil
}

func ffmpegHash(path string) (uint64, error) {
	args := []string{"-v", "error"}
	if !IsStillImage(path) {
		args = append(args, "-ss", "0.5")
	}
	args = append(args, "-i", path, "-frames:v", "1",
		"-vf", fmt.Sprintf("scale=%d:%d:flags=area,format=gray", hashCols, hashRows),
		"-f", "rawvideo", "-")
	out, err := exec.Command("ffmpeg", args...).Output()
	if err != nil || len(out) != hashCols*hashRows {
		return 0, fmt.Errorf("%s: %w", filepath.Base(path), ErrNotPicture)
	}
	var hash uint64
	for row := 0; row < hashRows; row++ {
		for col := 0; col < hashCols-1; col++ {
			hash <<= 1
			if out[row*hashCols+col] > out[row*hashCols+col+1] {
				hash |= 1
			}
		}
	}
	return hash, nil
}

func hashImage(img image.Image) uint64 {
	b := img.Bounds()
	var cells [hashRows][hashCols]float64
	for row := 0; row < hashRows; row++ {
		for col := 0; col < hashCols; col++ {
			x0 := b.Min.X + col*b.Dx()/hashCols
			x1 := b.Min.X + (col+1)*b.Dx()/hashCols
			y0 := b.Min.Y + row*b.Dy()/hashRows
			y1 := b.Min.Y + (row+1)*b.Dy()/hashRows
			cells[row][col] = cellBrightness(img, x0, x1, y0, y1)
		}
	}
	var hash uint64
	for row := 0; row < hashRows; row++ {
		for col := 0; col < hashCols-1; col++ {
			hash <<= 1
			if cells[row][col] > cells[row][col+1] {
				hash |= 1
			}
		}
	}
	return hash
}

func cellBrightness(img image.Image, x0, x1, y0, y1 int) float64 {
	if x1 <= x0 {
		x1 = x0 + 1
	}
	if y1 <= y0 {
		y1 = y0 + 1
	}
	var sum float64
	n := 0
	for i := 0; i < hashSamples; i++ {
		y := y0 + (2*i+1)*(y1-y0)/(2*hashSamples)
		for j := 0; j < hashSamples; j++ {
			x := x0 + (2*j+1)*(x1-x0)/(2*hashSamples)
			r, g, bl, _ := img.At(x, y).RGBA()
			sum += 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(bl)
			n++
		}
	}
	return sum / float64(n)
}

// HashDistance counts the bits that differ between two hashes.
func HashDistance(a, b uint64) int {
	return bits.OnesCount64(a ^ b)
}
