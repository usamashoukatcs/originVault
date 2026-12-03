package main

import (
	"fmt"
	"net/http"

	"github.com/originvault/pipeline"
)

// handleGenerateBlogPost adapts the project's script into a WordPress-ready blog post.
func handleGenerateBlogPost(w http.ResponseWriter, r *http.Request) {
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

	result, err := pipeline.GenerateBlogPost(cfg.AnthropicAPIKey, cfg.Channel.Niche, p.Title, p.Summary, p.Script)
	if err != nil {
		jsonErr(w, 500, fmt.Sprintf("failed to generate blog post: %v", err))
		return
	}

	proj, _ := store.GetProject(id)
	proj.BlogPost = result
	if err := store.SaveProject(proj); err != nil {
		jsonErr(w, 500, fmt.Sprintf("failed to save project: %v", err))
		return
	}
	jsonOK(w, result)
}

// handlePublishBlogPost publishes the project's generated blog post to WordPress.
func handlePublishBlogPost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := store.GetProject(id)
	if err != nil {
		jsonErr(w, 404, err.Error())
		return
	}
	if p.BlogPost == nil {
		jsonErr(w, 400, "generate a blog post first")
		return
	}

	var body struct {
		Status string `json:"status"` // "draft" | "publish"
	}
	if err := decodeOptionalJSON(r, &body); err != nil {
		jsonErr(w, 400, "invalid JSON body")
		return
	}
	if body.Status == "" {
		body.Status = "draft"
	}

	link, postID, err := pipeline.PublishWordPressPost(wpCfg, *p.BlogPost, body.Status)
	if err != nil {
		jsonErr(w, 502, fmt.Sprintf("failed to publish: %v", err))
		return
	}

	proj, _ := store.GetProject(id)
	proj.BlogPost.PublishedURL = link
	proj.BlogPost.PublishedID = postID
	if err := store.SaveProject(proj); err != nil {
		jsonErr(w, 500, fmt.Sprintf("failed to save project: %v", err))
		return
	}
	jsonOK(w, map[string]any{"url": link, "post_id": postID, "status": body.Status})
}

// handleGenerateEngagement writes a pinned comment, Community post and poll for the video.
func handleGenerateEngagement(w http.ResponseWriter, r *http.Request) {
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

	pack, err := pipeline.GenerateEngagement(cfg.AnthropicAPIKey, cfg.Channel.Niche, p.Title, p.Summary, p.Script)
	if err != nil {
		jsonErr(w, 502, fmt.Sprintf("failed to generate engagement pack: %s", shortErr(err)))
		return
	}

	proj, _ := store.GetProject(id)
	proj.Engagement = pack
	if err := store.SaveProject(proj); err != nil {
		jsonErr(w, 500, fmt.Sprintf("failed to save project: %v", err))
		return
	}
	jsonOK(w, pack)
}

// handleGenerateTitleVariants writes alternative titles for YouTube's title A/B test.
func handleGenerateTitleVariants(w http.ResponseWriter, r *http.Request) {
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

	variants, err := pipeline.GenerateTitleVariants(cfg.AnthropicAPIKey, cfg.Channel.Niche, p.Title, p.Summary, p.Script)
	if err != nil {
		jsonErr(w, 502, fmt.Sprintf("failed to generate titles: %s", shortErr(err)))
		return
	}
	if len(variants) == 0 {
		jsonErr(w, 502, "no usable titles came back, try again")
		return
	}

	proj, _ := store.GetProject(id)
	proj.TitleVariants = variants
	if err := store.SaveProject(proj); err != nil {
		jsonErr(w, 500, fmt.Sprintf("failed to save project: %v", err))
		return
	}
	jsonOK(w, variants)
}
