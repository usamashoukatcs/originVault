package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/originvault/pipeline"
)

const (
	thumbnailMaxBytes = 2 << 20
	kitMaxBytes       = 1 << 20
)

type uploadKit struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Warnings    []string `json:"warnings"`
}

func (k uploadKit) validate() error {
	switch {
	case strings.TrimSpace(k.Title) == "":
		return fmt.Errorf("the title is empty")
	case utf8.RuneCountInString(k.Title) > 100:
		return fmt.Errorf("the title is over YouTube's 100 character limit")
	case utf8.RuneCountInString(k.Description) > 5000:
		return fmt.Errorf("the description is over YouTube's 5000 character limit")
	case strings.ContainsAny(k.Title+k.Description, "<>"):
		return fmt.Errorf("YouTube does not allow < or > in the title or description")
	}
	return nil
}

func findThumbnail(dir string) string {
	for _, ext := range []string{".jpg", ".jpeg", ".png"} {
		path := filepath.Join(dir, "thumbnail"+ext)
		if fileExists(path) {
			return path
		}
	}
	return ""
}

func thumbnailNotes(path string) []string {
	if path == "" {
		return []string{"No thumbnail image was found in the project folder. Make one from thumbnail.html and upload it in YouTube Studio."}
	}
	var notes []string
	if info, err := os.Stat(path); err == nil && info.Size() > thumbnailMaxBytes {
		notes = append(notes, fmt.Sprintf("The thumbnail is %.1f MB; YouTube only accepts up to 2 MB. Compress it before uploading.", float64(info.Size())/(1<<20)))
	}
	f, err := os.Open(path)
	if err != nil {
		return append(notes, "The thumbnail could not be read.")
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	switch {
	case err != nil:
		notes = append(notes, "The thumbnail could not be read as an image.")
	case cfg.Width < 640:
		notes = append(notes, fmt.Sprintf("The thumbnail is only %dx%d; YouTube needs at least 640 wide and recommends 1280x720.", cfg.Width, cfg.Height))
	case cfg.Width*9 != cfg.Height*16:
		notes = append(notes, fmt.Sprintf("The thumbnail is %dx%d, not 16:9, so YouTube will add bars or crop it.", cfg.Width, cfg.Height))
	}
	return notes
}

func uploadReadme(p *Project, kit uploadKit, files, notes []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Upload package: %s\n\nFiles\n", kit.Title)
	for _, f := range files {
		fmt.Fprintf(&b, "  - %s\n", f)
	}
	b.WriteString("\nIn YouTube Studio\n")
	steps := []string{
		"Create > Upload videos, and pick the .mp4.",
		"Paste title.txt into Title and description.txt into Description.",
	}
	if fileListed(files, "thumbnail") {
		steps = append(steps, "Upload the thumbnail image under Thumbnail.")
	}
	if len(kit.Tags) > 0 {
		steps = append(steps, "Show more > Tags: paste tags.txt.")
	}
	if fileListed(files, "captions.srt") {
		steps = append(steps, "Subtitles > Add language > Upload file > With timing: pick captions.srt.")
	}
	if p.PublishAt != "" {
		steps = append(steps, "Visibility > Schedule: "+p.PublishAt+".")
	}
	if fileListed(files, "pinned-comment.txt") {
		steps = append(steps, "After it goes live, post pinned-comment.txt as a comment and pin it.")
	}
	for i, s := range steps {
		fmt.Fprintf(&b, "  %d. %s\n", i+1, s)
	}
	if all := append(append([]string{}, kit.Warnings...), notes...); len(all) > 0 {
		b.WriteString("\nCheck before publishing\n")
		for _, w := range all {
			fmt.Fprintf(&b, "  - %s\n", w)
		}
	}
	return b.String()
}

func fileListed(files []string, prefix string) bool {
	for _, f := range files {
		if strings.HasPrefix(f, prefix) {
			return true
		}
	}
	return false
}

func zipText(zw *zip.Writer, name, text string) error {
	f, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Now()})
	if err != nil {
		return err
	}
	_, err = io.WriteString(f, strings.TrimSpace(text)+"\n")
	return err
}

func zipFile(zw *zip.Writer, name, path string) error {
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	dst, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store, Modified: info.ModTime()})
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	return err
}

func writeUploadPackage(w io.Writer, p *Project, kit uploadKit) error {
	zw := zip.NewWriter(w)
	videoName := sanitize(kit.Title) + ".mp4"
	files := []string{videoName, "title.txt", "description.txt"}
	if err := zipFile(zw, videoName, p.VideoPath); err != nil {
		return fmt.Errorf("add video: %w", err)
	}
	texts := [][2]string{{"title.txt", kit.Title}, {"description.txt", kit.Description}}
	if len(kit.Tags) > 0 {
		texts = append(texts, [2]string{"tags.txt", strings.Join(kit.Tags, ", ")})
		files = append(files, "tags.txt")
	}
	if words, _, ok := voiceTiming(p); ok {
		texts = append(texts, [2]string{"captions.srt", pipeline.BuildSRT(words)})
		files = append(files, "captions.srt")
	}
	if e := p.Engagement; e != nil {
		if e.PinnedComment != "" {
			texts = append(texts, [2]string{"pinned-comment.txt", e.PinnedComment})
			files = append(files, "pinned-comment.txt")
		}
		if e.CommunityPost != "" {
			texts = append(texts, [2]string{"community-post.txt", e.CommunityPost})
			files = append(files, "community-post.txt")
		}
		if e.PollQuestion != "" {
			poll := e.PollQuestion
			for _, o := range e.PollOptions {
				poll += "\n- " + o
			}
			texts = append(texts, [2]string{"poll.txt", poll})
			files = append(files, "poll.txt")
		}
	}
	for _, t := range texts {
		if err := zipText(zw, t[0], t[1]); err != nil {
			return fmt.Errorf("add %s: %w", t[0], err)
		}
	}
	thumb := findThumbnail(p.OutputDir)
	if thumb != "" {
		name := "thumbnail" + filepath.Ext(thumb)
		if err := zipFile(zw, name, thumb); err != nil {
			return fmt.Errorf("add thumbnail: %w", err)
		}
		files = append(files, name)
	}
	if err := zipText(zw, "README.txt", uploadReadme(p, kit, files, thumbnailNotes(thumb))); err != nil {
		return fmt.Errorf("add README: %w", err)
	}
	return zw.Close()
}

func handleUploadPackage(w http.ResponseWriter, r *http.Request) {
	p, err := store.GetProject(r.PathValue("id"))
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	if _, ok := readyVideo(p); !ok {
		jsonErr(w, http.StatusBadRequest, "video not ready yet")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, kitMaxBytes)
	var kit uploadKit
	if err := json.Unmarshal([]byte(r.FormValue("kit")), &kit); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid upload kit")
		return
	}
	if err := kit.validate(); err != nil {
		jsonErr(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s-upload.zip\"", sanitize(kit.Title)))
	if err := writeUploadPackage(w, p, kit); err != nil {
		fmt.Printf("[upload-package] %s: %v\n", p.ID, err)
	}
}
