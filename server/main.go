package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/originvault/pipeline"
	"gopkg.in/yaml.v3"
)

// Config mirrors the CLI config struct.
type Config struct {
	AnthropicAPIKey   string `yaml:"anthropic_api_key"`
	PexelsAPIKey      string `yaml:"pexels_api_key"`
	PixabayAPIKey     string `yaml:"pixabay_api_key"`
	UnsplashAccessKey string `yaml:"unsplash_access_key"`
	FalAPIKey         string `yaml:"fal_api_key"`
	OpenAIAPIKey      string `yaml:"openai_api_key"`
	ImagenAPIKey      string `yaml:"imagen_api_key"`
	Voice             struct {
		Voice string `yaml:"voice"`
		Model string `yaml:"model"`
	} `yaml:"voice"`
	Channel struct {
		Niche          string `yaml:"niche"`
		VideoLengthMin int    `yaml:"video_length_min"`
		VideoLengthMax int    `yaml:"video_length_max"`
	} `yaml:"channel"`
	Research struct {
		SerperAPIKey string `yaml:"serper_api_key"`
		NewsAPIKey   string `yaml:"news_api_key"`
	} `yaml:"research"`
	Search struct {
		SerpAPIKey   string `yaml:"serp_api_key"`
		FlickrAPIKey string `yaml:"flickr_api_key"`
		GoogleAPIKey string `yaml:"google_api_key"`
		GoogleCSEID  string `yaml:"google_cse_id"`
		BingAPIKey   string `yaml:"bing_api_key"`
	} `yaml:"search"`
	WordPress struct {
		SiteURL     string `yaml:"site_url"`
		Username    string `yaml:"username"`
		AppPassword string `yaml:"app_password"`
	} `yaml:"wordpress"`
	OutputDir string `yaml:"output_dir"`
	Server    struct {
		Host           string   `yaml:"host"`
		Port           int      `yaml:"port"`
		AllowedOrigins []string `yaml:"allowed_origins"`
	} `yaml:"server"`
}

var (
	cfg         *Config
	store       *Store
	voiceCfg    pipeline.VoiceConfig
	footageCfg  pipeline.FootageConfig
	researchCfg pipeline.ResearchConfig
	wpCfg       pipeline.WordPressConfig
)

func main() {
	var err error
	// look for config.yaml in cwd, then parent (so `./server` binary works from project root)
	cfgPath := "config.yaml"
	if _, e := os.Stat(cfgPath); os.IsNotExist(e) {
		cfgPath = filepath.Join("..", "config.yaml")
	}
	cfg, err = loadConfig(cfgPath)
	if err != nil {
		fmt.Printf("ERROR loading config: %v\n", err)
		os.Exit(1)
	}

	voiceCfg = pipeline.VoiceConfig{
		APIKey: cfg.OpenAIAPIKey,
		Voice:  cfg.Voice.Voice,
		Model:  cfg.Voice.Model,
	}
	footageCfg = pipeline.FootageConfig{
		PexelsAPIKey:      cfg.PexelsAPIKey,
		PixabayAPIKey:     cfg.PixabayAPIKey,
		UnsplashAccessKey: cfg.UnsplashAccessKey,
		FalAPIKey:         cfg.FalAPIKey,
		ImagenAPIKey:      cfg.ImagenAPIKey,
		DALLEAPIKey:       cfg.OpenAIAPIKey,
	}
	researchCfg = pipeline.ResearchConfig{
		SerperAPIKey: cfg.Research.SerperAPIKey,
		NewsAPIKey:   cfg.Research.NewsAPIKey,
	}
	wpCfg = pipeline.WordPressConfig{
		SiteURL:     cfg.WordPress.SiteURL,
		Username:    cfg.WordPress.Username,
		AppPassword: cfg.WordPress.AppPassword,
	}

	outDir := cfg.OutputDir
	if outDir == "" {
		outDir = "output"
	}
	store = NewStore(outDir)

	port := 8080
	if cfg.Server.Port > 0 {
		port = cfg.Server.Port
	}

	mux := http.NewServeMux()

	// ── Projects ──────────────────────────────────────────────────────────────
	mux.HandleFunc("GET /api/projects", handleListProjects)
	mux.HandleFunc("POST /api/projects", handleCreateProject)
	mux.HandleFunc("GET /api/projects/{id}", handleGetProject)
	mux.HandleFunc("PATCH /api/projects/{id}", handlePatchProject)
	mux.HandleFunc("DELETE /api/projects/{id}", handleDeleteProject)

	// ── Async pipeline steps ──────────────────────────────────────────────────
	mux.HandleFunc("GET /api/projects/{id}/status", handleProjectStatus)
	mux.HandleFunc("POST /api/projects/{id}/generate", handleGenerateScript)
	mux.HandleFunc("POST /api/projects/{id}/voice", handleGenerateVoice)
	mux.HandleFunc("POST /api/projects/{id}/assemble", handleAssemble)
	mux.HandleFunc("GET /api/projects/{id}/download", handleDownload)
	mux.HandleFunc("GET /api/projects/{id}/stream", handleStreamVideo)
	mux.HandleFunc("GET /api/projects/{id}/captions", handleDownloadCaptions)
	mux.HandleFunc("POST /api/projects/{id}/chapters", handleGenerateChapters)
	mux.HandleFunc("POST /api/projects/{id}/engagement", handleGenerateEngagement)
	mux.HandleFunc("POST /api/projects/{id}/title-variants", handleGenerateTitleVariants)
	mux.HandleFunc("POST /api/projects/{id}/stats", handleSaveStat)
	mux.HandleFunc("DELETE /api/projects/{id}/stats/{date}", handleDeleteStat)
	mux.HandleFunc("POST /api/projects/{id}/thumbnail", handleGenerateThumbnail)
	mux.HandleFunc("POST /api/projects/{id}/thumbnail-prompt", handleThumbnailPrompt)
	mux.HandleFunc("GET /api/projects/{id}/thumbnail-image", handleThumbnailImage)
	mux.HandleFunc("POST /api/projects/{id}/blog-post", handleGenerateBlogPost)
	mux.HandleFunc("POST /api/projects/{id}/blog-post/publish", handlePublishBlogPost)
	mux.HandleFunc("POST /api/projects/{id}/shorts", handleAssembleShorts)
	mux.HandleFunc("GET /api/projects/{id}/shorts/{idx}/download", handleDownloadShort)
	mux.HandleFunc("GET /api/projects/{id}/picture-check", handlePictureCheck)
	mux.HandleFunc("POST /api/projects/{id}/link-check", handleLinkCheck)
	mux.HandleFunc("GET /api/projects/{id}/clips", handleListClips)
	mux.HandleFunc("POST /api/projects/{id}/clips", handleCreateClip)
	mux.HandleFunc("GET /api/projects/{id}/clips/{file}", handleServeClip)
	mux.HandleFunc("DELETE /api/projects/{id}/clips/{file}", handleDeleteClip)

	// ── Cue clip selection ────────────────────────────────────────────────────
	mux.HandleFunc("POST /api/projects/{id}/cues/{idx}/select", handleSelectClip)
	mux.HandleFunc("DELETE /api/projects/{id}/cues/{idx}/select", handleClearClip)
	mux.HandleFunc("DELETE /api/projects/{id}/cues/{idx}/clips/{clipIdx}", handleRemoveClipFromSequence)
	mux.HandleFunc("GET /api/projects/{id}/missing-clips", handleMissingClips)
	mux.HandleFunc("GET /api/projects/{id}/credits", handleCredits)
	mux.HandleFunc("GET /api/projects/{id}/pacing", handlePacing)
	mux.HandleFunc("GET /api/projects/{id}/opening", handleOpening)
	mux.HandleFunc("GET /api/projects/{id}/loudness", handleLoudness)
	mux.HandleFunc("GET /api/projects/{id}/screen-check", handleScreenCheck)
	mux.HandleFunc("POST /api/projects/{id}/upload-package", handleUploadPackage)
	mux.HandleFunc("POST /api/projects/{id}/loudness/fix", handleFixLoudness)
	mux.HandleFunc("GET /api/projects/{id}/end-screen", handleEndScreen)
	mux.HandleFunc("POST /api/projects/{id}/end-screen/fix", handleFixEndScreen)
	mux.HandleFunc("POST /api/projects/{id}/cues/{idx}/ai-generate", handleGenerateAIImage)

	// ── Overlays ──────────────────────────────────────────────────────────────
	mux.HandleFunc("GET /api/projects/{id}/overlays", handleListOverlays)
	mux.HandleFunc("POST /api/projects/{id}/overlays", handleCreateOverlay)
	mux.HandleFunc("PUT /api/projects/{id}/overlays/{oid}", handleUpdateOverlay)
	mux.HandleFunc("DELETE /api/projects/{id}/overlays/{oid}", handleDeleteOverlay)

	// ── Ideas ─────────────────────────────────────────────────────────────────────
	mux.HandleFunc("GET /api/ideas", handleListIdeas)
	mux.HandleFunc("POST /api/ideas/generate", handleGenerateIdeas)
	mux.HandleFunc("GET /api/ideas/export", handleExportIdeas)
	mux.HandleFunc("POST /api/ideas/{iid}/expand", handleExpandIdea)
	mux.HandleFunc("DELETE /api/ideas/{iid}", handleDeleteIdea)
	mux.HandleFunc("POST /api/ideas/{iid}/project", handleCreateProjectFromIdea)

	// ── Image search ──────────────────────────────────────────────────────────
	mux.HandleFunc("GET /api/search", handleSearch)

	// ── Transcription ─────────────────────────────────────────────────────────
	mux.HandleFunc("POST /api/transcribe", handleTranscribe)

	// ── Serve generated output files (AI images, thumbnails) ─────────────────
	mux.Handle("/output/", http.StripPrefix("/output/", http.FileServer(http.Dir(store.RootDir()))))

	// ── Serve React static files ──────────────────────────────────────────────
	// look in cwd, then parent, like config.yaml (README runs the server from server/)
	webDist := "web/dist"
	if _, e := os.Stat(webDist); os.IsNotExist(e) {
		webDist = filepath.Join("..", "web", "dist")
	}
	if _, err := os.Stat(webDist); err == nil {
		mux.Handle("/assets/", http.FileServer(http.Dir(webDist)))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/api/") {
				http.ServeFile(w, r, filepath.Join(webDist, "index.html"))
			}
		})
	}

	host := cfg.Server.Host
	if host == "" {
		host = "127.0.0.1"
	}

	handler := localOnlyMiddleware(mux, host, port, cfg.Server.AllowedOrigins)
	fmt.Printf("OriginVault dashboard → http://localhost:%d\n", port)
	srv := &http.Server{
		Addr:         net.JoinHostPort(host, strconv.Itoa(port)),
		Handler:      handler,
		ReadTimeout:  10 * time.Minute,
		WriteTimeout: 10 * time.Minute,
	}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Printf("Server error: %v\n", err)
		os.Exit(1)
	}
}

func localOnlyMiddleware(next http.Handler, host string, port int, extraOrigins []string) http.Handler {
	allowedHosts := map[string]bool{"localhost": true, "127.0.0.1": true, "::1": true}
	if host != "0.0.0.0" && host != "::" {
		allowedHosts[host] = true
	}

	allowedOrigins := map[string]bool{}
	for _, h := range []string{"localhost", "127.0.0.1"} {
		allowedOrigins[fmt.Sprintf("http://%s:%d", h, port)] = true
		allowedOrigins["http://"+h+":5173"] = true
	}
	for _, o := range extraOrigins {
		allowedOrigins[strings.TrimRight(o, "/")] = true
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqHost := r.Host
		if h, _, err := net.SplitHostPort(reqHost); err == nil {
			reqHost = h
		}
		reqHost = strings.Trim(reqHost, "[]")
		if !allowedHosts[reqHost] {
			jsonErr(w, http.StatusForbidden, "host not allowed")
			return
		}

		w.Header().Add("Vary", "Origin")
		if origin := r.Header.Get("Origin"); origin != "" {
			if !allowedOrigins[origin] {
				jsonErr(w, http.StatusForbidden, "origin not allowed")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func decodeOptionalJSON(r *http.Request, v any) error {
	err := json.NewDecoder(r.Body).Decode(v)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

func saveProject(p *Project) {
	if err := store.SaveProject(p); err != nil {
		fmt.Printf("[store] could not save project %s: %v\n", p.ID, err)
	}
}

func updateIdea(idea Idea) {
	if err := store.UpdateIdea(idea); err != nil {
		fmt.Printf("[store] could not save idea %s: %v\n", idea.ID, err)
	}
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read config: %w", err)
	}
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("cannot parse config: %w", err)
	}
	return &c, nil
}
