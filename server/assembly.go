package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/originvault/pipeline"
)

// matches clip_01_1.mp4, clip_02_3.mp4, etc. (image→video intermediates)
var intermediateClipRe = regexp.MustCompile(`^clip_\d{2}_\d+\.mp4$`)

// shortErr truncates error messages to 200 chars so FFmpeg stderr doesn't bloat the status log.
func shortErr(err error) string {
	s := err.Error()
	// Keep only the first line (FFmpeg prints a config dump after the actual error message)
	if nl := strings.Index(s, "\n"); nl > 0 {
		s = s[:nl]
	}
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// dohTransport is a shared HTTP transport that resolves DNS via HTTPS (DoH)
// so downloads work even when the system DNS (127.0.0.53) misbehaves.
var dohTransport = &http.Transport{
	DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, addr)
		}
		// Try system DNS first (fast path)
		if ips, err := net.DefaultResolver.LookupHost(ctx, host); err == nil && len(ips) > 0 {
			return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ips[0], port))
		}
		// Fall back to DNS-over-HTTPS via Cloudflare then Google
		for _, endpoint := range []string{
			"https://1.1.1.1/dns-query?name=" + url.QueryEscape(host) + "&type=A",
			"https://8.8.8.8/dns-query?name=" + url.QueryEscape(host) + "&type=A",
		} {
			req, err := http.NewRequest("GET", endpoint, nil)
			if err != nil {
				continue
			}
			req.Header.Set("Accept", "application/dns-json")
			resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
			if err != nil {
				continue
			}
			var result struct {
				Answer []struct {
					Type int    `json:"type"`
					Data string `json:"data"`
				} `json:"Answer"`
			}
			decodeErr := json.NewDecoder(resp.Body).Decode(&result)
			_ = resp.Body.Close()
			if decodeErr != nil {
				continue
			}
			for _, a := range result.Answer {
				if a.Type == 1 {
					return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, net.JoinHostPort(a.Data, port))
				}
			}
		}
		return nil, fmt.Errorf("could not resolve %s (system DNS and DoH both failed)", host)
	},
}

// handleGenerateVoice kicks off voiceover generation + Whisper transcription.
func handleGenerateVoice(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	if p.Script == "" {
		jsonErr(w, 400, "script not generated yet")
		return
	}
	if p.Status == "voicing" {
		jsonErr(w, 409, "voiceover already in progress")
		return
	}

	store.SetStatus(id, "voicing", "Generating voiceover...")
	jsonOK(w, map[string]string{"status": "voicing"})

	go func() {
		logf := func(format string, args ...any) {
			line := fmt.Sprintf(format, args...)
			fmt.Println("[voice]", line)
			store.AppendLog(id, line)
		}

		voicePath := filepath.Join(p.OutputDir, "voiceover.mp3")
		tsPath := filepath.Join(p.OutputDir, "voiceover_timestamps.json")

		// skip if already exists
		if _, err := os.Stat(voicePath); err == nil {
			logf("Voiceover already exists, loading...")
		} else {
			logf("Calling OpenAI TTS...")
			_, genErr := pipeline.GenerateVoiceover(p.Script, voicePath, voiceCfg)
			if genErr != nil {
				store.SetStatus(id, "error", fmt.Sprintf("TTS failed: %v", genErr))
				return
			}
			logf("Voiceover saved.")
		}

		// Whisper transcription for precise word timestamps
		if _, err := os.Stat(tsPath); err == nil {
			logf("Timestamps already exist, skipping Whisper.")
		} else {
			logf("Transcribing with Whisper for word timestamps...")
			wts, tsErr := pipeline.TranscribeWithTimestamps(cfg.OpenAIAPIKey, voicePath)
			if tsErr != nil {
				logf("WARNING: Whisper failed (%s), will use even timing during assembly", shortErr(tsErr))
			} else {
				data, _ := json.MarshalIndent(wts, "", "  ")
				if err := os.WriteFile(tsPath, data, 0o600); err != nil {
					logf("WARNING: could not cache timestamps: %v", err)
				}
				logf("Transcribed %d words.", len(wts))
			}
		}

		store.SetStatus(id, "voice_done", "Voiceover ready. You can now assemble the video.")
	}()
}

// handleAssemble starts the final video assembly using the user-selected clips.
func handleAssemble(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	if p.Status == "assembling" {
		jsonErr(w, 409, "assembly already in progress")
		return
	}
	if p.Script == "" {
		jsonErr(w, 400, "script not generated yet")
		return
	}

	store.SetStatus(id, "assembling", "Starting assembly...")
	jsonOK(w, map[string]string{"status": "assembling"})

	go func() {
		logf := func(format string, args ...any) {
			line := fmt.Sprintf(format, args...)
			fmt.Println("[asm]", line)
			store.AppendLog(id, line)
		}

		proj, err := store.GetProject(id)
		if err != nil {
			return
		}

		// 1. Load or generate voiceover
		voicePath := filepath.Join(proj.OutputDir, "voiceover.mp3")
		if _, err := os.Stat(voicePath); os.IsNotExist(err) {
			logf("Generating voiceover...")
			if _, genErr := pipeline.GenerateVoiceover(proj.Script, voicePath, voiceCfg); genErr != nil {
				store.SetStatus(id, "error", fmt.Sprintf("TTS failed: %v", genErr))
				return
			}
			logf("Voiceover done.")
		}

		// 2. Load voiceover result with word timestamps
		voiceResult, loadErr := pipeline.LoadVoiceoverResult(voicePath, proj.Script)
		if loadErr != nil {
			store.SetStatus(id, "error", fmt.Sprintf("failed to load voiceover: %v", loadErr))
			return
		}
		tsPath := filepath.Join(proj.OutputDir, "voiceover_timestamps.json")
		if data, err := os.ReadFile(tsPath); err == nil {
			var wts []pipeline.WordTimestamp
			if json.Unmarshal(data, &wts) == nil {
				voiceResult.WordTimestamps = wts
				logf("Loaded %d word timestamps.", len(wts))
			}
		}
		if len(voiceResult.WordTimestamps) == 0 {
			logf("No timestamps cached — transcribing now...")
			wts, tsErr := pipeline.TranscribeWithTimestamps(cfg.OpenAIAPIKey, voicePath)
			if tsErr == nil {
				voiceResult.WordTimestamps = wts
				data, _ := json.MarshalIndent(wts, "", "  ")
				if err := os.WriteFile(tsPath, data, 0o600); err != nil {
					logf("WARNING: could not cache timestamps: %v", err)
				}
				logf("Transcribed %d words.", len(wts))
			} else {
				logf("WARNING: Whisper failed, using even timing: %s", shortErr(tsErr))
			}
		}

		// 3. Build clip groups from cue selections; fall back to auto-download for unselected cues
		clipGroups, cues := buildClipPaths(proj, logf)
		if len(clipGroups) == 0 {
			store.SetStatus(id, "error", "No clips available — select at least one image per cue")
			return
		}

		// 4. Assemble
		logf("Assembling video (%d cues)...", len(clipGroups))
		videoPath := filepath.Join(proj.OutputDir, "draft_video.mp4")
		if asmErr := pipeline.AssembleVideo(proj.Title, voiceResult, proj.Script, cues, clipGroups, videoPath); asmErr != nil {
			store.SetStatus(id, "error", fmt.Sprintf("Assembly failed: %v", asmErr))
			return
		}
		logf("Draft video assembled.")

		// Clean up intermediate files left in the output directory:
		//   clip_01_1.mp4, clip_01_2.mp4  — image→video conversions
		//   clip_01_seq.mp4               — multi-clip sequence concat
		// Kept: clip_01.mp4 (selected clip), original .jpg/.png images, voiceover, draft video.
		if entries, err := os.ReadDir(proj.OutputDir); err == nil {
			for _, e := range entries {
				n := e.Name()
				if strings.HasSuffix(n, "_seq.mp4") || isConvertedImageClip(proj.OutputDir, n) {
					_ = os.Remove(filepath.Join(proj.OutputDir, n))
				}
			}
		}

		// 5. Build overlays: auto hook-text + user-defined
		autoOverlays := buildAutoOverlays(proj, voiceResult)
		allOverlays := append(autoOverlays, proj.Overlays...)
		if len(allOverlays) > 0 {
			logf("Burning %d overlay(s) (%d auto hook-text, %d user-defined)...", len(allOverlays), len(autoOverlays), len(proj.Overlays))
			withOverlays := filepath.Join(proj.OutputDir, "final_video.mp4")
			if ovErr := burnOverlays(videoPath, withOverlays, allOverlays); ovErr != nil {
				logf("WARNING: overlay burn failed (%s) — using draft video", shortErr(ovErr))
			} else {
				videoPath = withOverlays
				logf("Overlays applied.")
			}
		}

		logf("Levelling audio to %.0f LUFS for YouTube...", pipeline.LoudnessTarget)
		if l, lErr := pipeline.NormalizeLoudness(videoPath); lErr != nil {
			logf("WARNING: audio levelling failed (%s) — video keeps its original volume", shortErr(lErr))
		} else {
			logf("Audio at %.1f LUFS, peaks at %.1f dBTP.", l.Integrated, l.TruePeak)
			if cErr := saveLoudness(proj, videoPath, l); cErr != nil {
				logf("WARNING: cannot save loudness reading: %v", cErr)
			}
		}

		// 6. Copy final video to exports/ folder for easy access without browser download
		exportsDir := filepath.Join(store.RootDir(), "exports")
		if err := os.MkdirAll(exportsDir, 0o750); err != nil {
			logf("WARNING: cannot create exports folder: %v", err)
		}
		exportName := sanitize(proj.Title) + ".mp4"
		exportPath := filepath.Join(exportsDir, exportName)
		if cpErr := copyFile(videoPath, exportPath); cpErr == nil {
			logf("Video saved to: %s", exportPath)
		}

		reloaded, getErr := store.GetProject(id)
		if getErr != nil {
			fmt.Printf("[assembly] project %s disappeared: %v\n", id, getErr)
			return
		}
		proj = reloaded
		proj.VideoPath = videoPath
		proj.Status = "done"
		proj.StatusLog = append(proj.StatusLog, fmt.Sprintf("Done! Video saved to: %s", exportPath))
		saveProject(proj)
	}()
}

// isConvertedImageClip reports whether name (e.g. clip_04_1.mp4) is a video that
// ensureVideo made from a picture with the same name, so it can be rebuilt and
// is safe to delete. Downloaded stock videos use the same naming but have no
// picture next to them, and must be kept: deleting them lost the user's picks.
func isConvertedImageClip(dir, name string) bool {
	if !intermediateClipRe.MatchString(name) {
		return false
	}
	base := strings.TrimSuffix(name, ".mp4")
	for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp"} {
		if _, err := os.Stat(filepath.Join(dir, base+ext)); err == nil {
			return true
		}
	}
	return false
}

// ensureVideo returns a video path for the given clip. If the clip is already an
// MP4 it is returned as-is. Images (.jpg/.jpeg/.png/.webp) are converted to a
// short MP4 alongside the original file (cached — skipped if already done).
func ensureVideo(clipPath, outputDir string, logf func(string, ...any)) string {
	ext := strings.ToLower(filepath.Ext(clipPath))
	if ext == ".mp4" {
		return clipPath
	}
	videoPath := strings.TrimSuffix(clipPath, filepath.Ext(clipPath)) + ".mp4"
	if _, err := os.Stat(videoPath); err == nil {
		return videoPath // already converted
	}
	logf("Converting image → video: %s", filepath.Base(clipPath))
	if err := imageToVideoStatic(clipPath, videoPath, 30.0); err != nil {
		logf("WARNING: image→video failed (%s), using image path", shortErr(err))
		return clipPath
	}
	return videoPath
}

// buildClipPaths returns a clip group per cue and their ClipCues.
// Each group holds 1–3 video paths for that cue; AssembleVideo sub-divides the phrase
// duration evenly across the group so every clip gets equal screen time.
func buildClipPaths(proj *Project, logf func(string, ...any)) ([][]string, []pipeline.ClipCue) {
	var clipGroups [][]string
	var cues []pipeline.ClipCue

	for i, dc := range proj.Cues {
		cues = append(cues, dc.ClipCue)

		// Collect valid clips from the sequence, converting images to video on demand
		var valid []string
		for _, c := range dc.SelectedClips {
			if _, err := os.Stat(c.ClipPath); err != nil {
				continue
			}
			p := ensureVideo(c.ClipPath, proj.OutputDir, logf)
			valid = append(valid, p)
		}
		// Backward compat: fall back to legacy single-clip field
		if len(valid) == 0 && dc.SelectedClipPath != "" {
			if _, err := os.Stat(dc.SelectedClipPath); err == nil {
				p := ensureVideo(dc.SelectedClipPath, proj.OutputDir, logf)
				valid = []string{p}
			}
		}

		if len(valid) > 0 {
			clipGroups = append(clipGroups, valid)
			logf("Cue %d: %d clip(s) — each gets equal sub-duration", i+1, len(valid))
			continue
		}

		// auto-download for unselected cue
		logf("Cue %d: no selection, auto-downloading for %q...", i+1, dc.Keyword)
		clipPath := filepath.Join(proj.OutputDir, fmt.Sprintf("clip_%02d.mp4", i+1))
		src, autoErr := pipeline.GetBestClipPublic(footageCfg, dc.ClipCue, clipPath, false, proj.Research)
		if autoErr != nil {
			logf("  WARNING cue %d: auto-download failed (%s), using placeholder", i+1, shortErr(autoErr))
		} else {
			logf("  Cue %d: auto [%s]", i+1, src.Source)
		}
		clipGroups = append(clipGroups, []string{clipPath})
	}
	return clipGroups, cues
}

// concatenateClips joins multiple MP4 clips into one using FFmpeg concat filter.
// Each clip gets equal screen time within the cue's duration (trimClip handles final timing).
func concatenateClips(clips []string, outputPath string) error {
	args := []string{"-y"}
	for _, c := range clips {
		args = append(args, "-i", c)
	}
	var inputs string
	for i := range clips {
		inputs += fmt.Sprintf("[%d:v]", i)
	}
	filter := fmt.Sprintf("%sconcat=n=%d:v=1:a=0[outv]", inputs, len(clips))
	args = append(args,
		"-filter_complex", filter,
		"-map", "[outv]",
		"-c:v", "libx264", "-preset", "ultrafast", "-an",
		outputPath,
	)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w\n%s", err, string(out))
	}
	return nil
}

// burnOverlays re-encodes the video with all user-defined text overlays.
func burnOverlays(inputPath, outputPath string, overlays []Overlay) error {
	// build a single -vf filter chain from all overlays
	textDir, err := os.MkdirTemp("", "originvault-overlays-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(textDir)

	var parts []string
	for i, ov := range overlays {
		if msg := validateOverlay(&ov); msg != "" {
			return fmt.Errorf("invalid overlay %s: %s", ov.ID, msg)
		}

		textFile := filepath.Join(textDir, fmt.Sprintf("overlay_%d.txt", i))
		if err := os.WriteFile(textFile, []byte(ov.Text), 0o600); err != nil {
			return err
		}
		if strings.ContainsAny(textFile, "'\\:,;[]") {
			return fmt.Errorf("unsafe temp path for overlay text")
		}

		var xExpr string
		if ov.Centered {
			xExpr = "(w-tw)/2"
		} else {
			xExpr = fmt.Sprintf("w*%.4f/100", ov.X)
		}
		yExpr := fmt.Sprintf("h*%.4f/100", ov.Y)

		fontStyle := "Liberation Sans"
		if ov.Bold {
			fontStyle = "Liberation Sans Bold"
		}
		color := ov.Color
		if color == "" {
			color = "white"
		}
		fs := ov.FontSize
		if fs == 0 {
			fs = 40
		}
		bgOpacity := ov.BgOpacity
		if bgOpacity <= 0 {
			bgOpacity = 0
		}

		dt := fmt.Sprintf(
			"drawtext=textfile='%s':expansion=none:fontcolor=%s:fontsize=%d:font=%s:x=%s:y=%s:enable='between(t,%.2f,%.2f)'",
			textFile, color, fs, fontStyle, xExpr, yExpr, ov.StartTime, ov.EndTime,
		)
		if bgOpacity > 0 {
			dt += fmt.Sprintf(":box=1:boxcolor=black@%.2f:boxborderw=10", bgOpacity)
		}
		parts = append(parts, dt)
	}

	vf := strings.Join(parts, ",")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", "-y",
		"-i", inputPath,
		"-vf", vf,
		"-c:v", "libx264", "-preset", "fast",
		"-c:a", "copy",
		outputPath,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg overlay failed: %w\n%s", err, string(out))
	}
	return nil
}

// handleDownload streams the assembled video file to the browser.
func handleDownload(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	if p.VideoPath == "" || p.Status != "done" {
		jsonErr(w, 400, "video not ready yet")
		return
	}
	f, err := os.Open(p.VideoPath)
	if err != nil {
		jsonErr(w, 500, fmt.Sprintf("cannot open video: %v", err))
		return
	}
	defer f.Close()

	info, _ := f.Stat()
	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.mp4\"", sanitize(p.Title)))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", info.Size()))
	if _, err := io.Copy(w, f); err != nil {
		fmt.Printf("[download] video transfer stopped: %v\n", err)
	}
}

// handleStreamVideo serves the assembled video with Range support for in-browser playback.
func handleStreamVideo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	if p.VideoPath == "" || p.Status != "done" {
		jsonErr(w, 400, "video not ready yet")
		return
	}
	f, err := os.Open(p.VideoPath)
	if err != nil {
		jsonErr(w, 500, fmt.Sprintf("cannot open video: %v", err))
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		jsonErr(w, 500, "cannot stat video")
		return
	}
	w.Header().Set("Content-Type", "video/mp4")
	http.ServeContent(w, r, p.VideoPath, info.ModTime(), f)
}

// loadWordTimestamps returns the voiceover's word timestamps. If they were not
// saved during voiceover generation, they are transcribed now and cached.
// The int is the HTTP status to use when err is non-nil.
func loadWordTimestamps(p *Project) ([]pipeline.WordTimestamp, int, error) {
	voicePath := filepath.Join(p.OutputDir, "voiceover.mp3")
	tsPath := filepath.Join(p.OutputDir, "voiceover_timestamps.json")

	var words []pipeline.WordTimestamp
	if data, err := os.ReadFile(tsPath); err == nil {
		if err := json.Unmarshal(data, &words); err != nil {
			return nil, 500, fmt.Errorf("cannot parse timestamps: %v", err)
		}
	} else {
		if _, err := os.Stat(voicePath); err != nil {
			return nil, 400, fmt.Errorf("voiceover not generated yet")
		}
		words, err = pipeline.TranscribeWithTimestamps(cfg.OpenAIAPIKey, voicePath)
		if err != nil {
			return nil, 502, fmt.Errorf("transcription failed: %s", shortErr(err))
		}
		data, _ := json.MarshalIndent(words, "", "  ")
		if err := os.WriteFile(tsPath, data, 0o600); err != nil {
			fmt.Printf("[captions] could not cache timestamps: %v\n", err)
		}
	}
	if len(words) == 0 {
		return nil, 400, fmt.Errorf("no words found in voiceover")
	}
	return words, 0, nil
}

// handleDownloadCaptions serves an SRT subtitle file for the long-form video,
// built from the voiceover's word timestamps.
func handleDownloadCaptions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	words, code, err := loadWordTimestamps(p)
	if err != nil {
		jsonErr(w, code, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/x-subrip; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.srt\"", sanitize(p.Title)))
	if _, err := io.WriteString(w, pipeline.BuildSRT(words)); err != nil {
		fmt.Printf("[captions] write failed: %v\n", err)
	}
}

// handleGenerateChapters splits the script into sections, finds where each
// starts in the voiceover and asks Claude for chapter titles. The result is
// saved on the project so it can be pasted into the YouTube description.
func handleGenerateChapters(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	if p.Script == "" {
		jsonErr(w, 400, "script not generated yet")
		return
	}
	words, code, err := loadWordTimestamps(p)
	if err != nil {
		jsonErr(w, code, err.Error())
		return
	}

	// about one chapter every 90 seconds, between 4 and 10
	duration := words[len(words)-1].End
	n := min(max(int(duration/90), 4), 10)
	sections := pipeline.SplitChapterSections(p.Script, words, n)
	if len(sections) < 3 {
		jsonErr(w, 400, "video is too short for chapters (YouTube needs at least 3 of 10s or more)")
		return
	}
	titles, err := pipeline.GenerateChapterTitles(cfg.AnthropicAPIKey, p.Title, sections)
	if err != nil {
		jsonErr(w, 502, fmt.Sprintf("failed to generate chapter titles: %s", shortErr(err)))
		return
	}
	chapters := make([]pipeline.Chapter, len(sections))
	for i, s := range sections {
		chapters[i] = pipeline.Chapter{Start: s.Start, Title: titles[i]}
	}

	proj, _ := store.GetProject(id)
	proj.Chapters = chapters
	if err := store.SaveProject(proj); err != nil {
		jsonErr(w, 500, fmt.Sprintf("failed to save project: %v", err))
		return
	}
	jsonOK(w, map[string]any{"chapters": chapters, "text": pipeline.FormatChapters(chapters)})
}

func sanitize(title string) string {
	var b strings.Builder
	for _, c := range strings.ToLower(title) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
		} else {
			b.WriteRune('-')
		}
	}
	s := b.String()
	if len(s) > 60 {
		s = s[:60]
	}
	return strings.Trim(s, "-")
}

// downloadClipFile downloads a remote file to destPath.
const maxClipBytes = 1 << 30

func downloadClipFile(fileURL, destPath string) error {
	if u, err := url.Parse(fileURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("download_url must be an http(s) link")
	}

	// Strip UTM/tracking query params from Wikimedia URLs — they trigger stricter rate limits
	if strings.Contains(fileURL, "upload.wikimedia.org") {
		if u, err := url.Parse(fileURL); err == nil {
			u.RawQuery = ""
			fileURL = u.String()
		}
	}

	// Derive referer from the image's own origin — hotlink-protected hosts reject foreign referers.
	referer := "https://commons.wikimedia.org/"
	if parsed, err := url.Parse(fileURL); err == nil {
		referer = parsed.Scheme + "://" + parsed.Host + "/"
	}

	client := &http.Client{Timeout: 5 * time.Minute, Transport: dohTransport}
	delays := []time.Duration{0, 5 * time.Second, 20 * time.Second, 45 * time.Second}
	for attempt, delay := range delays {
		if delay > 0 {
			time.Sleep(delay)
		}
		req, err := http.NewRequest("GET", fileURL, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
		req.Header.Set("Accept", "image/jpeg,image/png,image/webp,*/*")
		req.Header.Set("Referer", referer)
		resp, err := client.Do(req)
		if err != nil {
			if attempt == len(delays)-1 {
				return err
			}
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			_ = resp.Body.Close()
			if attempt == len(delays)-1 {
				return fmt.Errorf("download rate limited (429) after %d retries — try again in a minute", len(delays))
			}
			continue
		}
		if resp.StatusCode == http.StatusForbidden {
			_ = resp.Body.Close()
			return fmt.Errorf("image blocked by source site (403) — pick a different result")
		}
		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			return fmt.Errorf("HTTP %d downloading %s", resp.StatusCode, fileURL)
		}
		out, err := os.Create(destPath)
		if err != nil {
			_ = resp.Body.Close()
			return err
		}
		n, err := io.Copy(out, io.LimitReader(resp.Body, maxClipBytes+1))
		_ = resp.Body.Close()
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
		if err == nil && n > maxClipBytes {
			_ = os.Remove(destPath)
			return fmt.Errorf("file is larger than 1 GB")
		}
		return err
	}
	return fmt.Errorf("download failed after retries: %s", fileURL)
}

// imageToVideoStatic converts a still image to a static MP4 (30fps 1fps trick).
// Duration should be generous (30s) — trimClip will cut it to the right length during assembly.
func imageToVideoStatic(imagePath, outputPath string, duration float64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	filter := "scale=1920:1080:force_original_aspect_ratio=decrease:flags=lanczos,pad=1920:1080:(ow-iw)/2:(oh-ih)/2:color=black,setsar=1,format=yuv420p"
	cmd := exec.CommandContext(ctx, "ffmpeg", "-y",
		"-loop", "1",
		"-i", imagePath,
		"-vf", filter,
		"-t", fmt.Sprintf("%.2f", duration),
		"-r", "1",
		"-threads", "2",
		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-an",
		outputPath,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w\n%s", err, string(out))
	}
	return nil
}

func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0o600)
}

// buildAutoOverlays creates centered hook-text overlays from cues that have HookText set.
// Each overlay displays for 3 seconds starting at the cue's phrase time.
func buildAutoOverlays(proj *Project, voiceResult *pipeline.VoiceoverResult) []Overlay {
	if len(voiceResult.WordTimestamps) == 0 {
		return nil
	}
	var overlays []Overlay
	searchFrom := 0
	for i, dc := range proj.Cues {
		if dc.HookText == "" {
			t, next := pipeline.FindPhraseTimeFromWords(dc.Phrase, voiceResult.WordTimestamps, searchFrom)
			searchFrom = next
			_ = t
			continue
		}
		t, next := pipeline.FindPhraseTimeFromWords(dc.Phrase, voiceResult.WordTimestamps, searchFrom)
		searchFrom = next
		if t < 0 {
			continue
		}
		overlays = append(overlays, Overlay{
			ID:        fmt.Sprintf("auto_%d", i),
			Text:      dc.HookText,
			X:         50,
			Y:         78,
			StartTime: t,
			EndTime:   t + 3.0,
			FontSize:  60,
			Color:     "white",
			Bold:      true,
			BgOpacity: 0.65,
			Centered:  true,
		})
	}
	return overlays
}

// handleGenerateThumbnail asks Claude to design a YouTube thumbnail as an HTML/CSS file.
// Open the saved thumbnail.html in a browser and screenshot at 1280×720.
func handleGenerateThumbnail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	if p.Script == "" {
		jsonErr(w, 400, "script not generated yet")
		return
	}

	jsonOK(w, map[string]string{"status": "generating_thumbnail"})

	go func() {
		logf := func(format string, args ...any) {
			line := fmt.Sprintf(format, args...)
			fmt.Println("[thumb]", line)
			store.AppendLog(id, line)
		}

		hookLine := extractThumbnailHook(p)
		thumbPath := filepath.Join(p.OutputDir, "thumbnail.html")

		imageFile := findProjectImageFile(p)
		logf("Designing thumbnail — hook: %q, image: %q", hookLine, imageFile)
		tcfg := pipeline.ThumbnailConfig{
			HookLine:  hookLine,
			Title:     p.Title,
			Topic:     p.Topic,
			Script:    p.Script,
			ImageFile: imageFile,
		}
		if err := pipeline.GenerateThumbnailHTML(cfg.AnthropicAPIKey, tcfg, thumbPath); err != nil {
			logf("Thumbnail failed: %v", err)
			return
		}
		logf("Thumbnail HTML saved: thumbnail.html — open in browser and screenshot at 1280×720")

		proj, err := store.GetProject(id)
		if err != nil {
			logf("Thumbnail saved, but the project could not be reloaded: %v", err)
			return
		}
		proj.ThumbnailPath = thumbPath
		saveProject(proj)
	}()
}

// extractThumbnailHook picks the best 2-5 word hook line for the thumbnail.
// Uses the first hook_text from cues; falls back to meaningful words from the title.
func extractThumbnailHook(p *Project) string {
	for _, c := range p.Cues {
		if c.HookText != "" {
			return c.HookText
		}
	}
	skip := map[string]bool{
		"the": true, "a": true, "an": true, "of": true,
		"and": true, "in": true, "on": true, "at": true, "to": true,
	}
	var words []string
	for _, w := range strings.Fields(p.Title) {
		if !skip[strings.ToLower(w)] {
			words = append(words, w)
		}
		if len(words) == 4 {
			break
		}
	}
	if len(words) == 0 {
		return p.Topic
	}
	return strings.Join(words, " ")
}

// findProjectImageFile returns the filename (not full path) of the best clip image in the
// project output directory, suitable for use as a thumbnail background.
// Returns "" if no image is found.
func findProjectImageFile(proj *Project) string {
	isImg := func(name string) bool {
		ext := strings.ToLower(filepath.Ext(name))
		return ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".webp"
	}

	// prefer images from selected clips (most relevant to the content)
	for _, cue := range proj.Cues {
		for _, clip := range cue.SelectedClips {
			if isImg(clip.ClipPath) {
				if _, err := os.Stat(clip.ClipPath); err == nil {
					return filepath.Base(clip.ClipPath)
				}
			}
		}
		if isImg(cue.SelectedClipPath) {
			if _, err := os.Stat(cue.SelectedClipPath); err == nil {
				return filepath.Base(cue.SelectedClipPath)
			}
		}
	}

	// fallback: any image in the output dir (skip thumbnail files)
	entries, _ := os.ReadDir(proj.OutputDir)
	for _, e := range entries {
		name := e.Name()
		if isImg(name) && !strings.HasPrefix(name, "thumbnail") {
			return name
		}
	}
	return ""
}

// copyFile copies a file from src to dst.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
