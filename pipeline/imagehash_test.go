package pipeline

import (
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func scene(w, h int, flip bool) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			fx, fy := float64(x)/float64(w), float64(y)/float64(h)
			if flip {
				fx = 1 - fx
			}
			v := uint8(255 * fx * fy)
			if fx > 0.3 && fx < 0.5 && fy > 0.2 && fy < 0.7 {
				v = 230
			}
			img.Set(x, y, color.RGBA{v, uint8(255 * fy), 90, 255})
		}
	}
	return img
}

func save(t *testing.T, path string, img image.Image) string {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if filepath.Ext(path) == ".png" {
		err = png.Encode(f, img)
	} else {
		err = jpeg.Encode(f, img, &jpeg.Options{Quality: 40})
	}
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestImageHash(t *testing.T) {
	dir := t.TempDir()
	orig := save(t, filepath.Join(dir, "a.png"), scene(1200, 800, false))
	small := save(t, filepath.Join(dir, "b.jpg"), scene(400, 267, false))
	other := save(t, filepath.Join(dir, "c.jpg"), scene(1200, 800, true))

	ha, err := ImageHash(orig)
	if err != nil {
		t.Fatal(err)
	}
	hb, err := ImageHash(small)
	if err != nil {
		t.Fatal(err)
	}
	hc, err := ImageHash(other)
	if err != nil {
		t.Fatal(err)
	}
	if d := HashDistance(ha, hb); d > SameImageLimit {
		t.Fatalf("a smaller, re-compressed copy is %d bits away", d)
	}
	if d := HashDistance(ha, hc); d <= SameImageLimit {
		t.Fatalf("a different picture is only %d bits away", d)
	}

	page := filepath.Join(dir, "page.jpg")
	if err := os.WriteFile(page, []byte("<html><script>location.href='https://example.com'</script></html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ImageHash(page); !errors.Is(err, ErrNotPicture) {
		t.Fatalf("a web page saved as .jpg: %v", err)
	}
	if _, err := ImageHash(filepath.Join(dir, "missing.jpg")); err == nil {
		t.Fatal("missing file must fail")
	}
	if _, err := exec.LookPath("ffmpeg"); err == nil {
		webp := filepath.Join(dir, "d.jpg")
		if out, err := exec.Command("ffmpeg", "-v", "error", "-i", orig, "-c:v", "libwebp", "-f", "webp", webp).CombinedOutput(); err != nil {
			t.Fatalf("make webp: %v %s", err, out)
		}
		hd, err := ImageHash(webp)
		if err != nil {
			t.Fatal(err)
		}
		if d := HashDistance(ha, hd); d > SameImageLimit {
			t.Fatalf("a WebP copy saved as .jpg is %d bits away", d)
		}
	}
	if !IsStillImage("x/clip_01_1.JPG") || IsStillImage("clip_02_1.mp4") {
		t.Fatal("IsStillImage")
	}
}
