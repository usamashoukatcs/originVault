import type { Project, ProjectSummary, SearchResult, Overlay, Idea, ThumbnailPromptResult, BlogPostResult, Chapter, EngagementPack, TitleVariant, VideoStat, MissingClips, CreditsReport, PacingReport, LoudnessReport, ScreenReport, ShortClip, PictureReport, LinkReport, OpeningReport, EndScreenReport } from './types'

const BASE = '/api'

async function req<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(BASE + path, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : {},
    body: body ? JSON.stringify(body) : undefined,
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error || `HTTP ${res.status}`)
  }
  return res.json()
}

// Projects
export const api = {
  listProjects: () => req<ProjectSummary[]>('GET', '/projects'),
  getProject: (id: string) => req<Project>('GET', `/projects/${id}`),
  createProject: (topic: string) =>
    req<Project>('POST', '/projects', { topic }),
  deleteProject: (id: string) => req<void>('DELETE', `/projects/${id}`),
  patchProject: (id: string, body: { script?: string; title?: string; description?: string; keywords?: string[]; hashtags?: string[]; publish_at?: string; video_url?: string }) =>
    req<Project>('PATCH', `/projects/${id}`, body),

  // Async steps
  getStatus: (id: string) =>
    req<{ status: string; log: string[] }>('GET', `/projects/${id}/status`),
  generateScript: (
    id: string,
    opts: { subject?: string; video_length_min?: number; video_length_max?: number }
  ) => req<{ status: string }>('POST', `/projects/${id}/generate`, opts),
  generateVoice: (id: string) =>
    req<{ status: string }>('POST', `/projects/${id}/voice`),
  assemble: (id: string) =>
    req<{ status: string }>('POST', `/projects/${id}/assemble`),
  downloadURL: (id: string) => `${BASE}/projects/${id}/download`,
  streamURL:   (id: string) => `${BASE}/projects/${id}/stream`,
  thumbnailImageURL: (id: string) => `${BASE}/projects/${id}/thumbnail-image`,
  uploadPackageURL: (id: string) => `${BASE}/projects/${id}/upload-package`,
  captionsURL: (id: string) => `${BASE}/projects/${id}/captions`,
  generateChapters: (id: string) =>
    req<{ chapters: Chapter[]; text: string }>('POST', `/projects/${id}/chapters`),
  generateEngagement: (id: string) =>
    req<EngagementPack>('POST', `/projects/${id}/engagement`),
  generateTitleVariants: (id: string) =>
    req<TitleVariant[]>('POST', `/projects/${id}/title-variants`),
  saveStat: (id: string, stat: VideoStat) =>
    req<Project>('POST', `/projects/${id}/stats`, stat),
  deleteStat: (id: string, date: string) =>
    req<Project>('DELETE', `/projects/${id}/stats/${date}`),

  // Cue selection
  selectClip: (
    id: string,
    idx: number,
    result: SearchResult
  ) =>
    req<{ clip_path: string }>('POST', `/projects/${id}/cues/${idx}/select`, {
      download_url: result.download_url,
      thumb_url:    result.thumb_url,
      page_url:     result.page_url,
      source:       result.source,
      is_video:     result.is_video,
    }),
  clearClip: (id: string, idx: number) =>
    req<void>('DELETE', `/projects/${id}/cues/${idx}/select`),
  pacing: (id: string) => req<PacingReport>('GET', `/projects/${id}/pacing`),
  screenCheck: (id: string) => req<ScreenReport>('GET', `/projects/${id}/screen-check`),
  loudness: (id: string) => req<LoudnessReport>('GET', `/projects/${id}/loudness`),
  fixLoudness: (id: string) => req<LoudnessReport>('POST', `/projects/${id}/loudness/fix`),
  pictureCheck: (id: string) => req<PictureReport>('GET', `/projects/${id}/picture-check`),
  endScreen: (id: string) => req<EndScreenReport>('GET', `/projects/${id}/end-screen`),
  fixEndScreen: (id: string, seconds: number) => req<EndScreenReport>('POST', `/projects/${id}/end-screen/fix`, { seconds }),
  opening: (id: string) => req<OpeningReport>('GET', `/projects/${id}/opening`),
  checkLinks: (id: string, text: string) => req<LinkReport>('POST', `/projects/${id}/link-check`, { text }),
  listClips: (id: string) => req<ShortClip[]>('GET', `/projects/${id}/clips`),
  createClip: (id: string, body: { start: number; end: number; headline: string }) =>
    req<ShortClip>('POST', `/projects/${id}/clips`, body),
  deleteClip: (id: string, file: string) => req<ShortClip[]>('DELETE', `/projects/${id}/clips/${encodeURIComponent(file)}`),
  clipURL: (id: string, file: string) => `${BASE}/projects/${id}/clips/${encodeURIComponent(file)}`,
  credits: (id: string) => req<CreditsReport>('GET', `/projects/${id}/credits`),
  missingClips: (id: string) => req<MissingClips[]>('GET', `/projects/${id}/missing-clips`),
  removeClipFromSequence: (id: string, idx: number, clipIdx: number) =>
    req<void>('DELETE', `/projects/${id}/cues/${idx}/clips/${clipIdx}`),
  generateAIImage: (id: string, idx: number, prompt: string, model: string) =>
    req<{ clip_path: string; source: string }>('POST', `/projects/${id}/cues/${idx}/ai-generate`, { prompt, model }),

  // Image search
  search: (params: {
    source: string
    query: string
    portrait?: boolean
    page?: number
  }): Promise<{ results: SearchResult[] }> => {
    const qs = new URLSearchParams({
      source: params.source,
      query: params.query,
      ...(params.portrait ? { portrait: 'true' } : {}),
      ...(params.page && params.page > 1 ? { page: String(params.page) } : {}),
    })
    return req('GET', `/search?${qs}`)
  },

  // Ideas
  listIdeas: () => req<Idea[]>('GET', '/ideas'),
  generateIdeas: (count: number) => req<Idea[]>('POST', '/ideas/generate', { count }),
  expandIdea: (id: string) => req<Idea>('POST', `/ideas/${id}/expand`),
  deleteIdea: (id: string) => req<void>('DELETE', `/ideas/${id}`),
  createProjectFromIdea: (id: string) => req<Project>('POST', `/ideas/${id}/project`),

  // Thumbnail prompt generation
  generateThumbnailPrompt: (id: string, theme: 'red' | 'gold' | 'blue') =>
    req<ThumbnailPromptResult>('POST', `/projects/${id}/thumbnail-prompt`, { theme }),

  // Overlays
  listOverlays: (id: string) => req<Overlay[]>('GET', `/projects/${id}/overlays`),
  createOverlay: (id: string, ov: Partial<Overlay>) =>
    req<Overlay>('POST', `/projects/${id}/overlays`, ov),
  updateOverlay: (id: string, oid: string, ov: Partial<Overlay>) =>
    req<Overlay>('PUT', `/projects/${id}/overlays/${oid}`, ov),
  deleteOverlay: (id: string, oid: string) =>
    req<void>('DELETE', `/projects/${id}/overlays/${oid}`),

  // Blog post generation + WordPress publishing
  generateBlogPost: (id: string) =>
    req<BlogPostResult>('POST', `/projects/${id}/blog-post`),
  publishBlogPost: (id: string, status: 'draft' | 'publish') =>
    req<{ url: string; post_id: number; status: string }>('POST', `/projects/${id}/blog-post/publish`, { status }),

  // Shorts assembly
  assembleShorts: (id: string) =>
    req<{ status: string }>('POST', `/projects/${id}/shorts`),
  downloadShortURL: (id: string, idx: number) => `${BASE}/projects/${id}/shorts/${idx}/download`,
}
