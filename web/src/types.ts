export type ProjectStatus =
  | 'pending'
  | 'generating'
  | 'script_done'
  | 'voicing'
  | 'voice_done'
  | 'assembling'
  | 'done'
  | 'error'

export interface VideoStat {
  date: string           // YYYY-MM-DD
  views: number
  likes?: number
  comments?: number
  subscribers?: number
  ctr?: number           // impressions click-through rate, %
  avg_view_pct?: number  // average percentage viewed
}

export interface CuePace {
  cue: number
  seconds: number
  pictures: number
  per_picture: number
  slow: boolean
}

export interface PacingReport {
  available: boolean
  total: number
  cues: CuePace[]
  slow: number
}

export interface LoudnessReport {
  available: boolean
  integrated: number
  true_peak: number
  range: number
  target: number
  verdict: 'ok' | 'quiet' | 'loud' | 'peaks'
  error?: string
}

export interface ScreenIssue {
  start: number
  end: number
  cue: number
}

export interface LinkResult {
  url: string
  status: 'ok' | 'broken' | 'unsure'
  code?: number
  final_url?: string
  detail?: string
}

export interface LinkReport {
  links: LinkResult[]
  broken: number
  unsure: number
  skipped: number
}

export interface PictureUse {
  cue: number
  file: string
}

export interface PictureReport {
  checked: number
  duplicates: PictureUse[][]
  broken: PictureUse[]
}

export interface ShortClip {
  file: string
  start: number
  end: number
  headline?: string
  captions: boolean
  size: number
  created: string
}

export interface ScreenReport {
  available: boolean
  black: ScreenIssue[]
  silence: ScreenIssue[]
  error?: string
}

export interface CreditGroup {
  source: string
  label: string
  urls: string[]
}

export interface RiskyClip {
  cue: number
  host: string
  url: string
  licence: 'unknown' | 'agency'
}

export interface CreditsReport {
  total: number
  counts: Record<string, number>
  groups: CreditGroup[]
  risky: RiskyClip[]
  text: string
}

export interface MissingClips {
  cue: number
  keyword: string
  missing: string[]
  left: number
}

export interface ProductionStep {
  key: string
  label: string
  done: boolean
}

export interface ProjectSummary {
  id: string
  title: string
  topic: string
  status: ProjectStatus
  output_dir: string
  created_at: string
  checklist?: ProductionStep[]
  publish_at?: string
  video_url?: string
  latest_stat?: VideoStat
}

export interface Overlay {
  id: string
  text: string
  x: number        // 0–100 percentage of video width
  y: number        // 0–100 percentage of video height
  start_time: number
  end_time: number
  fontsize: number
  color: string
  bold: boolean
  bg_opacity: number
}

export interface StatCard {
  big_number: string
  label: string
  context: string
}

export interface ClipCue {
  phrase: string
  keyword: string
  image_query: string
  visual_type: string
  person: string
  company: string
  product: string
  news_ref: number
  animate: boolean
  lower_third: string
  stat?: StatCard
  pip_query: string
}

export interface SelectedClipInfo {
  clip_path: string
  source: string
  url: string
  thumb_url: string
}

export interface DashboardCue extends ClipCue {
  selected_clips?: SelectedClipInfo[]
  selected_clip_path: string
  selected_source: string
  selected_url: string
  selected_thumb_url: string
}

export interface BlogPostResult {
  title: string
  slug: string
  excerpt: string
  content_html: string
  tags: string[]
  categories: string[]
  published_url?: string
  published_id?: number
}

export interface ShortVideo {
  title: string
  hook: string
  script: string
  scenes: string[]
}

export interface Chapter {
  start: number
  title: string
}

export interface EngagementPack {
  pinned_comment: string
  community_post: string
  poll_question: string
  poll_options: string[]
}

export interface TitleVariant {
  title: string
  angle: string
}

// Research results are stored without JSON tags, so the keys are capitalised.
export interface ResearchSource {
  Title: string
  URL: string
  Excerpt?: string
}

export type ShortsStatus = '' | 'assembling' | 'done' | 'error'

export interface Project {
  id: string
  topic: string
  title: string
  summary: string
  description: string
  script: string
  keywords: string[]
  hashtags: string[]
  status: ProjectStatus
  status_log: string[]
  output_dir: string
  video_path: string
  created_at: string
  updated_at: string
  cues: DashboardCue[]
  overlays: Overlay[]
  blog_post?: BlogPostResult
  shorts?: ShortVideo[]
  short_paths?: string[]
  shorts_status?: ShortsStatus
  chapters?: Chapter[]
  engagement?: EngagementPack
  title_variants?: TitleVariant[]
  research?: ResearchSource[]
  publish_at?: string
  video_url?: string
  stats?: VideoStat[]
}

export type IdeaStatus = 'idea' | 'expanding' | 'ready' | 'error'

export interface Idea {
  id: string
  subject: string
  niche: string
  title: string
  summary: string
  description: string
  script: string
  keywords: string[]
  hashtags: string[]
  status: IdeaStatus
  error_msg?: string
  created_at: string
  updated_at: string
}

export interface ThumbnailPromptResult {
  focal_element: string
  visual_concept: string
  color_mood: string
  prompt: string
  negative_prompt: string
  text_overlay: string
  text_placement: string
  canva_tips: string
}

export interface SearchResult {
  thumb_url: string
  download_url: string
  page_url: string
  source: string
  score: number
  duration: number
  is_video: boolean
  width: number
  height: number
  title: string
}

export interface OpeningPicture {
  start: number
  seconds: number
  cue: number
}

export interface OpeningReport {
  available: boolean
  window: number
  first_word_at: number
  opening_line: string
  pictures: OpeningPicture[]
  changes: number
  longest: OpeningPicture
  subject: string
  subject_at: number
  warnings: string[]
}

export interface EndScreenReport {
  available: boolean
  error?: string
  video_seconds: number
  last_word_at: number
  room: number
  covered_words: string
  covered: number
}
