import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api'
import type { BlogPostResult, Chapter, EngagementPack, Overlay, TitleVariant, Project, ThumbnailPromptResult, MissingClips, CreditsReport, PacingReport, LoudnessReport, ScreenReport, PictureReport, PictureUse } from '../types'
import { checkScript } from '../scriptcheck'
import PerformanceCard from '../components/PerformanceCard'
import ShortCutter from '../components/ShortCutter'
import LinkCheck from '../components/LinkCheck'
import FeedPreview from '../components/FeedPreview'
import OpeningCheck from '../components/OpeningCheck'
import EndScreenBar from '../components/EndScreenBar'
import { DESCRIPTION_MAX, TITLE_MAX, formatChapters, hasGuessedTimestamps, sourcesBlock, uploadDescription, uploadTags, withSources } from '../upload'

export default function Assembly() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()

  const [project, setProject] = useState<Project | null>(null)
  const [loading, setLoading] = useState(true)
  const [log, setLog] = useState<string[]>([])
  const [polling, setPolling] = useState(false)
  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null)
  const logEndRef = useRef<HTMLDivElement>(null)

  // Thumbnail prompt state
  const [thumbPrompt, setThumbPrompt] = useState<ThumbnailPromptResult | null>(null)
  const [thumbTheme, setThumbTheme] = useState<'red' | 'gold' | 'blue'>('red')
  const [generatingThumb, setGeneratingThumb] = useState(false)
  const [thumbError, setThumbError] = useState('')
  const [copied, setCopied] = useState<string>('')

  // YouTube chapters state
  const [chapters, setChapters] = useState<Chapter[]>([])
  const [generatingChapters, setGeneratingChapters] = useState(false)
  const [chaptersError, setChaptersError] = useState('')

  // Engagement pack state
  const [engagement, setEngagement] = useState<EngagementPack | null>(null)
  const [generatingEngagement, setGeneratingEngagement] = useState(false)
  const [engagementError, setEngagementError] = useState('')

  // Title variants state
  const [titleVariants, setTitleVariants] = useState<TitleVariant[]>([])
  const [videoDuration, setVideoDuration] = useState(0)
  const [generatingTitles, setGeneratingTitles] = useState(false)
  const [titlesError, setTitlesError] = useState('')
  const [abPicks, setAbPicks] = useState<string[]>([])

  const [includeSources, setIncludeSources] = useState(true)

  // Blog post state
  const [blogPost, setBlogPost] = useState<BlogPostResult | null>(null)
  const [generatingBlog, setGeneratingBlog] = useState(false)
  const [blogError, setBlogError] = useState('')
  const [publishingBlog, setPublishingBlog] = useState(false)
  const [publishStatus, setPublishStatus] = useState<'draft' | 'publish'>('draft')

  // Shorts state
  const [assemblingShorts, setAssemblingShorts] = useState(false)
  const shortsPollRef = useRef<ReturnType<typeof setInterval> | null>(null)

  // Script editor state
  const [scriptDraft, setScriptDraft] = useState('')
  const [savingScript, setSavingScript] = useState(false)
  const [scriptSaved, setScriptSaved] = useState(false)
  const scriptCheck = useMemo(() => checkScript(scriptDraft), [scriptDraft])

  // Overlay editor state
  const [showOverlayForm, setShowOverlayForm] = useState(false)
  const [editingOverlay, setEditingOverlay] = useState<Overlay | null>(null)
  const [ovText, setOvText]           = useState('')
  const [ovX, setOvX]                 = useState(50)
  const [ovY, setOvY]                 = useState(85)
  const [ovStart, setOvStart]         = useState(0)
  const [ovEnd, setOvEnd]             = useState(5)
  const [ovSize, setOvSize]           = useState(40)
  const [ovColor, setOvColor]         = useState('white')
  const [ovBold, setOvBold]           = useState(true)
  const [ovBg, setOvBg]               = useState(0.6)
  const [savingOv, setSavingOv]       = useState(false)

  const [missing, setMissing] = useState<MissingClips[]>([])
  const [pictures, setPictures] = useState<PictureReport | null>(null)
  const [credits, setCredits] = useState<CreditsReport | null>(null)
  const [includeCredits, setIncludeCredits] = useState(true)
  const [pacing, setPacing] = useState<PacingReport | null>(null)
  const [loudness, setLoudness] = useState<LoudnessReport | null>(null)
  const [fixingLoudness, setFixingLoudness] = useState(false)
  const [loudnessError, setLoudnessError] = useState('')
  const [videoVersion, setVideoVersion] = useState(0)
  const [screen, setScreen] = useState<ScreenReport | null>(null)
  const playerRef = useRef<HTMLVideoElement>(null)

  useEffect(() => {
    if (!id) return
    api.getProject(id)
      .then(p => {
        setProject(p)
        setScriptDraft(p.script ?? '')
        setLog(p.status_log ?? [])
        setBlogPost(p.blog_post ?? null)
        setChapters(p.chapters ?? [])
        setEngagement(p.engagement ?? null)
        setTitleVariants(p.title_variants ?? [])
        setAssemblingShorts(p.shorts_status === 'assembling')
        setLoading(false)
      })
      .catch(() => setLoading(false))
  }, [id])

  useEffect(() => {
    if (!id) return
    api.missingClips(id).then(setMissing).catch(() => setMissing([]))
    api.pictureCheck(id).then(setPictures).catch(() => setPictures(null))
    api.credits(id).then(setCredits).catch(() => setCredits(null))
    api.pacing(id).then(setPacing).catch(() => setPacing(null))
  }, [id, project?.status])

  useEffect(() => {
    if (!id || project?.status !== 'done') return
    api.loudness(id).then(setLoudness).catch(() => setLoudness(null))
  }, [id, project?.status, videoVersion])

  useEffect(() => {
    if (!id || project?.status !== 'done') return
    setScreen(null)
    api.screenCheck(id).then(setScreen).catch(() => setScreen(null))
  }, [id, project?.status, videoVersion])

  async function handleFixLoudness() {
    if (!id) return
    setFixingLoudness(true)
    setLoudnessError('')
    try {
      setLoudness(await api.fixLoudness(id))
      setVideoVersion(v => v + 1)
    } catch (e) {
      setLoudnessError(e instanceof Error ? e.message : String(e))
    } finally {
      setFixingLoudness(false)
    }
  }

  useEffect(() => {
    logEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [log])

  function startPolling() {
    if (pollRef.current) return
    setPolling(true)
    pollRef.current = setInterval(async () => {
      if (!id) return
      try {
        const { status, log: newLog } = await api.getStatus(id)
        setLog(newLog ?? [])
        if (status !== 'assembling' && status !== 'voicing') {
          clearInterval(pollRef.current!)
          pollRef.current = null
          setPolling(false)
          const p = await api.getProject(id)
          setProject(p)
        }
      } catch { /* ignore */ }
    }, 2000)
  }

  useEffect(() => () => { if (pollRef.current) clearInterval(pollRef.current) }, [])

  async function handleVoice() {
    if (!id) return
    await api.generateVoice(id)
    startPolling()
  }

  async function handleAssemble() {
    if (!id) return
    await api.assemble(id)
    startPolling()
  }

  async function handleSaveScript() {
    if (!id) return
    setSavingScript(true)
    try {
      const updated = await api.patchProject(id, { script: scriptDraft })
      setProject(updated)
      setScriptSaved(true)
      setTimeout(() => setScriptSaved(false), 2500)
    } finally {
      setSavingScript(false)
    }
  }

  // Overlay CRUD
  function openNewOverlay() {
    setEditingOverlay(null)
    setOvText(''); setOvX(50); setOvY(85); setOvStart(0); setOvEnd(5)
    setOvSize(40); setOvColor('white'); setOvBold(true); setOvBg(0.6)
    setShowOverlayForm(true)
  }

  function openEditOverlay(ov: Overlay) {
    setEditingOverlay(ov)
    setOvText(ov.text); setOvX(ov.x); setOvY(ov.y)
    setOvStart(ov.start_time); setOvEnd(ov.end_time)
    setOvSize(ov.fontsize); setOvColor(ov.color); setOvBold(ov.bold); setOvBg(ov.bg_opacity)
    setShowOverlayForm(true)
  }

  async function saveOverlay() {
    if (!id || !ovText.trim()) return
    setSavingOv(true)
    try {
      const payload = {
        text: ovText, x: ovX, y: ovY,
        start_time: ovStart, end_time: ovEnd,
        fontsize: ovSize, color: ovColor, bold: ovBold, bg_opacity: ovBg,
      }
      if (editingOverlay) {
        await api.updateOverlay(id, editingOverlay.id, payload)
      } else {
        await api.createOverlay(id, payload)
      }
      const p = await api.getProject(id)
      setProject(p)
      setShowOverlayForm(false)
    } finally {
      setSavingOv(false)
    }
  }

  async function deleteOverlay(oid: string) {
    if (!id || !confirm('Delete this overlay?')) return
    await api.deleteOverlay(id, oid)
    const p = await api.getProject(id)
    setProject(p)
  }

  async function handleGenerateThumbPrompt() {
    if (!id) return
    setGeneratingThumb(true)
    setThumbError('')
    setThumbPrompt(null)
    try {
      const result = await api.generateThumbnailPrompt(id, thumbTheme)
      setThumbPrompt(result)
    } catch (e: any) {
      setThumbError(e.message || 'Failed to generate prompt')
    } finally {
      setGeneratingThumb(false)
    }
  }

  function copyText(text: string, key: string) {
    navigator.clipboard.writeText(text)
    setCopied(key)
    setTimeout(() => setCopied(''), 2000)
  }

  async function handleGenerateChapters() {
    if (!id) return
    setGeneratingChapters(true)
    setChaptersError('')
    try {
      const result = await api.generateChapters(id)
      setChapters(result.chapters)
      setProject(p => p ? { ...p, chapters: result.chapters } : p)
    } catch (e: any) {
      setChaptersError(e.message || 'Failed to generate chapters')
    } finally {
      setGeneratingChapters(false)
    }
  }

  async function handleGenerateEngagement() {
    if (!id) return
    setGeneratingEngagement(true)
    setEngagementError('')
    try {
      setEngagement(await api.generateEngagement(id))
    } catch (e: any) {
      setEngagementError(e.message || 'Failed to generate')
    } finally {
      setGeneratingEngagement(false)
    }
  }

  async function handleGenerateTitles() {
    if (!id) return
    setGeneratingTitles(true)
    setTitlesError('')
    try {
      setTitleVariants(await api.generateTitleVariants(id))
      setAbPicks([])
    } catch (e: any) {
      setTitlesError(e.message || 'Failed to generate titles')
    } finally {
      setGeneratingTitles(false)
    }
  }

  async function handleUseTitle(title: string) {
    if (!id || !project) return
    const previous = project.title
    const updated = await api.patchProject(id, { title })
    setProject(updated)
    // keep the old title in the list so it can be switched back
    setTitleVariants(vs => vs.map(v => v.title === title ? { title: previous, angle: 'previous title' } : v))
    setAbPicks(ps => ps.filter(t => t !== title))
  }

  function toggleAbPick(title: string) {
    setAbPicks(ps => ps.includes(title) ? ps.filter(t => t !== title) : ps.length < 2 ? [...ps, title] : ps)
  }

  async function handleGenerateBlogPost() {
    if (!id) return
    setGeneratingBlog(true)
    setBlogError('')
    try {
      const result = await api.generateBlogPost(id)
      setBlogPost(result)
    } catch (e: any) {
      setBlogError(e.message || 'Failed to generate blog post')
    } finally {
      setGeneratingBlog(false)
    }
  }

  async function handlePublishBlogPost() {
    if (!id) return
    setPublishingBlog(true)
    setBlogError('')
    try {
      const result = await api.publishBlogPost(id, publishStatus)
      setBlogPost(bp => bp ? { ...bp, published_url: result.url, published_id: result.post_id } : bp)
    } catch (e: any) {
      setBlogError(e.message || 'Failed to publish')
    } finally {
      setPublishingBlog(false)
    }
  }

  function startShortsPolling() {
    if (shortsPollRef.current) return
    shortsPollRef.current = setInterval(async () => {
      if (!id) return
      try {
        const latest = await api.getProject(id)
        if (latest.shorts_status !== 'assembling') {
          clearInterval(shortsPollRef.current!)
          shortsPollRef.current = null
          setAssemblingShorts(false)
          setProject(latest)
          setLog(latest.status_log ?? [])
        }
      } catch { /* ignore */ }
    }, 3000)
  }

  async function handleAssembleShorts() {
    if (!id) return
    setAssemblingShorts(true)
    await api.assembleShorts(id)
    startShortsPolling()
  }

  useEffect(() => () => { if (shortsPollRef.current) clearInterval(shortsPollRef.current) }, [])

  if (loading) {
    return <div className="min-h-screen flex items-center justify-center"><p className="text-gray-400">Loading...</p></div>
  }

  const p = project
  const doneCount  = p?.cues?.filter(c => c.selected_clip_path).length ?? 0
  const totalCues  = p?.cues?.length ?? 0
  const unassigned = totalCues - doneCount
  const isRunning  = p?.status === 'assembling' || p?.status === 'voicing'

  return (
    <div className="min-h-screen flex flex-col">
      <header className="border-b border-gray-800 px-8 py-4 flex items-center gap-4">
        <button className="text-gray-400 hover:text-white text-sm" onClick={() => navigate(`/projects/${id}/cues`)}>
          ← Cue Picker
        </button>
        <div className="flex-1">
          <h1 className="text-lg font-semibold text-white">{p?.title || 'Assembly'}</h1>
          <p className="text-xs text-gray-500">
            {doneCount}/{totalCues} cues assigned
            {unassigned > 0 && <span className="text-yellow-500 ml-2">· {unassigned} will auto-download</span>}
          </p>
        </div>
        {p?.status === 'done' && (
          <a href={api.downloadURL(id!) + (videoVersion ? `?v=${videoVersion}` : '')} download className="btn-primary">
            Download Video
          </a>
        )}
      </header>

      <main className="flex-1 px-8 py-8 max-w-4xl mx-auto w-full space-y-6">

        {/* Script summary */}
        {p && (
          <div className="card p-5 space-y-3">
            <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Script Summary</h2>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 text-sm">
              <div>
                <p className="text-gray-500 text-xs mb-0.5">Title</p>
                <p className="text-white font-medium">{p.title || '—'}</p>
              </div>
              <div>
                <p className="text-gray-500 text-xs mb-0.5">Summary</p>
                <p className="text-gray-300">{p.summary || '—'}</p>
              </div>
              {p.keywords?.length > 0 && (
                <div className="sm:col-span-2">
                  <p className="text-gray-500 text-xs mb-1">Keywords</p>
                  <div className="flex flex-wrap gap-1.5">
                    {p.keywords.map((k, i) => (
                      <span key={i} className="bg-gray-800 text-gray-400 text-xs px-2 py-0.5 rounded">{k}</span>
                    ))}
                  </div>
                </div>
              )}
            </div>
            {p.description && (
              <details className="text-sm">
                <summary className="text-gray-500 text-xs cursor-pointer hover:text-gray-300">Show description</summary>
                <pre className="mt-2 text-gray-400 text-xs whitespace-pre-wrap leading-relaxed">{p.description}</pre>
              </details>
            )}
          </div>
        )}

        {/* Script Editor */}
        {p && (
          <div className="card p-5 space-y-3">
            <div className="flex items-center justify-between gap-3">
              <div>
                <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Script</h2>
                <p className="text-xs text-gray-500 mt-0.5">Edit before generating voiceover — changes are saved to the project</p>
              </div>
              <button
                className="btn-secondary text-xs"
                disabled={savingScript || scriptDraft === (project?.script ?? '')}
                onClick={handleSaveScript}
              >
                {savingScript ? 'Saving…' : scriptSaved ? '✓ Saved' : 'Save Script'}
              </button>
            </div>
            <textarea
              className="w-full bg-gray-900 text-gray-300 text-xs rounded-lg p-3 font-mono leading-relaxed resize-y border border-gray-700 focus:border-indigo-500 focus:outline-none"
              rows={22}
              value={scriptDraft}
              onChange={e => { setScriptDraft(e.target.value); setScriptSaved(false) }}
              placeholder="Script will appear here after generation…"
            />
            {scriptCheck.words > 0 && (() => {
              const c = scriptCheck
              const issues = c.longSentences.length + c.longParagraphs.length + c.crutches.length + c.repeatedPhrases.length
              const mins = `${Math.floor(c.seconds / 60)}:${String(c.seconds % 60).padStart(2, '0')}`
              return (
                <details className="text-xs text-gray-400">
                  <summary className="cursor-pointer select-none">
                    {c.words.toLocaleString()} words · about {mins} of narration
                    {issues > 0
                      ? <span className="text-amber-400"> · {issues} thing{issues !== 1 ? 's' : ''} to tighten</span>
                      : <span className="text-green-400"> · reads cleanly</span>}
                  </summary>
                  <div className="mt-2 space-y-2 pl-3 border-l border-gray-800">
                    {c.longSentences.length > 0 && (
                      <div>
                        <p className="text-gray-300">Long sentences (hard to follow when spoken):</p>
                        <ul className="list-disc list-inside">
                          {c.longSentences.slice(0, 5).map((ls, i) => (
                            <li key={i}>{ls.words} words: “{ls.text.slice(0, 90)}{ls.text.length > 90 ? '…' : ''}”</li>
                          ))}
                        </ul>
                      </div>
                    )}
                    {c.longParagraphs.length > 0 && (
                      <p>Long paragraphs: {c.longParagraphs.map(lp => `#${lp.index} (${lp.words} words)`).join(', ')}</p>
                    )}
                    {c.crutches.length > 0 && (
                      <p>Filler words: {c.crutches.map(cr => `“${cr.phrase}” ×${cr.count}`).join(', ')}</p>
                    )}
                    {c.repeatedPhrases.length > 0 && (
                      <p>Repeated phrases: {c.repeatedPhrases.map(rp => `“${rp.phrase}” ×${rp.count}`).join(', ')}</p>
                    )}
                    {issues === 0 && <p>No long sentences, filler pile-ups or repeated phrases found.</p>}
                  </div>
                </details>
              )
            })()}
          </div>
        )}

        {/* AI Thumbnail Prompt — Imagine Art */}
        {p?.script && (
          <div className="card p-5 space-y-4">
            {/* Header */}
            <div className="flex items-center justify-between flex-wrap gap-3">
              <div>
                <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Thumbnail Prompt</h2>
                <p className="text-xs text-gray-500 mt-0.5">
                  Optimized for{' '}
                  <a href="https://www.imagine.art" target="_blank" rel="noopener noreferrer" className="text-blue-400 hover:underline">
                    Imagine Art ↗
                  </a>
                  {' '}· Set aspect ratio to 16:9 in the app
                </p>
              </div>
              <div className="flex items-center gap-2 flex-wrap">
                <span className="text-xs text-gray-500">Story tone:</span>
                {(['red', 'gold', 'blue'] as const).map(t => (
                  <button
                    key={t}
                    onClick={() => { setThumbTheme(t); setThumbPrompt(null) }}
                    className={`px-3 py-1 rounded text-xs font-medium transition-colors ${
                      thumbTheme === t
                        ? t === 'red' ? 'bg-red-800 text-red-200 ring-1 ring-red-600'
                          : t === 'gold' ? 'bg-yellow-800 text-yellow-200 ring-1 ring-yellow-600'
                          : 'bg-blue-800 text-blue-200 ring-1 ring-blue-600'
                        : 'bg-gray-800 text-gray-400 hover:bg-gray-700'
                    }`}
                  >
                    {t === 'red' ? 'Drama / Failure' : t === 'gold' ? 'Success / Rise' : 'Tech / Innovation'}
                  </button>
                ))}
                <button
                  className="btn-primary text-sm"
                  disabled={generatingThumb}
                  onClick={handleGenerateThumbPrompt}
                >
                  {generatingThumb ? 'Generating...' : thumbPrompt ? 'Regenerate' : 'Generate'}
                </button>
              </div>
            </div>

            {thumbError && <p className="text-red-400 text-sm">{thumbError}</p>}

            {generatingThumb && (
              <p className="text-gray-400 text-sm animate-pulse">Crafting your Imagine Art prompt...</p>
            )}

            {thumbPrompt && (
              <div className="space-y-4">

                {/* Concept overview */}
                <div className="bg-gray-900 rounded-lg px-4 py-3 border border-gray-700 grid grid-cols-1 sm:grid-cols-3 gap-2 text-xs">
                  <div>
                    <p className="text-gray-500 mb-0.5">Concept</p>
                    <p className="text-white font-semibold">{thumbPrompt.visual_concept}</p>
                  </div>
                  <div>
                    <p className="text-gray-500 mb-0.5">Subject</p>
                    <p className="text-gray-300">{thumbPrompt.focal_element}</p>
                  </div>
                  <div>
                    <p className="text-gray-500 mb-0.5">Mood</p>
                    <p className="text-gray-300">{thumbPrompt.color_mood}</p>
                  </div>
                </div>

                {/* Positive prompt */}
                <PromptBox
                  label="Positive Prompt"
                  sublabel="Paste into Imagine Art's main prompt field"
                  text={thumbPrompt.prompt}
                  copyKey="prompt"
                  copied={copied}
                  onCopy={copyText}
                />

                {/* Negative prompt */}
                <PromptBox
                  label="Negative Prompt"
                  sublabel="Paste into Imagine Art's negative prompt field"
                  text={thumbPrompt.negative_prompt}
                  copyKey="neg"
                  copied={copied}
                  onCopy={copyText}
                />

                {/* Text overlay */}
                <div className="bg-gray-900 rounded-lg px-4 py-3 border border-gray-700 space-y-2">
                  <div className="flex items-center justify-between">
                    <div>
                      <span className="text-xs font-semibold text-gray-300">Text Overlay</span>
                      <span className="text-xs text-gray-600 ml-2">Add this in Canva after generating the image</span>
                    </div>
                    <button
                      onClick={() => copyText(thumbPrompt.text_overlay, 'text')}
                      className="text-xs px-2 py-0.5 rounded bg-gray-800 hover:bg-gray-700 text-gray-400 hover:text-white transition-colors"
                    >
                      {copied === 'text' ? '✓ Copied' : 'Copy'}
                    </button>
                  </div>
                  <p
                    className="text-white font-black text-xl tracking-widest cursor-pointer select-all"
                    onClick={() => copyText(thumbPrompt.text_overlay, 'text')}
                  >
                    {thumbPrompt.text_overlay}
                  </p>
                  <p className="text-gray-500 text-xs">{thumbPrompt.text_placement}</p>
                </div>

                {/* Canva tips */}
                <details>
                  <summary className="text-xs text-gray-500 cursor-pointer hover:text-gray-300 select-none">
                    Canva finishing tips ▸
                  </summary>
                  <div className="mt-2 bg-gray-900 rounded-lg px-4 py-3 border border-gray-800">
                    <p className="text-gray-400 text-xs whitespace-pre-wrap leading-relaxed">{thumbPrompt.canva_tips}</p>
                  </div>
                </details>

                {/* Workflow reminder */}
                <div className="flex items-start gap-2 bg-blue-950/40 border border-blue-900/50 rounded-lg px-4 py-3 text-xs text-blue-300">
                  <span className="mt-0.5">ℹ</span>
                  <div className="space-y-0.5">
                    <p className="font-medium">Workflow: Imagine Art → download image → Canva → add text overlay → export 1280×720</p>
                    <p className="text-blue-400 opacity-75">In Imagine Art: set aspect ratio to 16:9, use Realistic Vision V5.1 or Imagine V5 model for best photorealism</p>
                  </div>
                </div>

              </div>
            )}
          </div>
        )}

        {/* YouTube chapters — timestamps from the voiceover, titles from Claude */}
        {p?.script && ['voice_done', 'assembling', 'done'].includes(p.status) && (
          <div className="card p-5 space-y-4">
            <div className="flex items-center justify-between flex-wrap gap-3">
              <div>
                <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">YouTube Chapters</h2>
                <p className="text-xs text-gray-500 mt-0.5">Timestamps matched to the voiceover — paste them into the video description</p>
              </div>
              <button className="btn-primary text-sm" disabled={generatingChapters} onClick={handleGenerateChapters}>
                {generatingChapters ? 'Generating...' : chapters.length ? 'Regenerate' : 'Generate'}
              </button>
            </div>
            {chaptersError && <p className="text-red-400 text-sm">{chaptersError}</p>}
            {generatingChapters && <p className="text-gray-400 text-sm animate-pulse">Finding section starts and writing titles...</p>}
            {chapters.length > 0 && (
              <PromptBox
                label="Chapters"
                sublabel={`${chapters.length} chapters`}
                text={formatChapters(chapters)}
                copyKey="chapters"
                copied={copied}
                onCopy={copyText}
              />
            )}
          </div>
        )}

        {/* Title variants — alternatives for YouTube's title A/B test */}
        {p?.script && (
          <div className="card p-5 space-y-4">
            <div className="flex items-center justify-between flex-wrap gap-3">
              <div>
                <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Title Variants</h2>
                <p className="text-xs text-gray-500 mt-0.5">Different angles on the title — pick 2 to test against the current one in YouTube's Test & Compare</p>
              </div>
              <button className="btn-primary text-sm" disabled={generatingTitles} onClick={handleGenerateTitles}>
                {generatingTitles ? 'Generating...' : titleVariants.length ? 'Regenerate' : 'Generate'}
              </button>
            </div>
            {titlesError && <p className="text-red-400 text-sm">{titlesError}</p>}
            {generatingTitles && <p className="text-gray-400 text-sm animate-pulse">Trying different angles...</p>}
            {titleVariants.length > 0 && (
              <div className="space-y-2">
                <div className="text-xs text-gray-500">Current: <span className="text-gray-200">{p.title}</span></div>
                {titleVariants.filter(v => v.title !== p.title).map((v, i) => {
                  const picked = abPicks.includes(v.title)
                  return (
                    <div key={i} className={`flex items-center gap-3 rounded-lg border px-3 py-2 ${picked ? 'border-indigo-500 bg-indigo-950/40' : 'border-gray-800 bg-gray-950'}`}>
                      <input
                        type="checkbox"
                        checked={picked}
                        disabled={!picked && abPicks.length >= 2}
                        onChange={() => toggleAbPick(v.title)}
                        title="Include in the A/B test"
                      />
                      <div className="flex-1 min-w-0">
                        <p className="text-sm text-white">{v.title}</p>
                        <p className="text-xs text-gray-500">{v.angle} · {v.title.length} chars</p>
                      </div>
                      <button className="text-xs px-2 py-0.5 rounded bg-gray-800 hover:bg-gray-700 text-gray-400 hover:text-white" onClick={() => copyText(v.title, `tv-${i}`)}>
                        {copied === `tv-${i}` ? '✓' : 'Copy'}
                      </button>
                      <button className="text-xs px-2 py-0.5 rounded bg-gray-800 hover:bg-gray-700 text-gray-400 hover:text-white" onClick={() => handleUseTitle(v.title)}>
                        Use as title
                      </button>
                    </div>
                  )
                })}
                {abPicks.length > 0 && (
                  <button
                    className="btn-secondary text-sm"
                    onClick={() => copyText([p.title, ...abPicks].join('\n'), 'ab-set')}
                  >
                    {copied === 'ab-set' ? '✓ Copied' : `Copy ${abPicks.length + 1} titles for Test & Compare`}
                  </button>
                )}
              </div>
            )}
          </div>
        )}

        {/* Upload kit — everything to paste into YouTube Studio */}
        {p?.title && p.description && (() => {
          const sources = sourcesBlock(p.research)
          const creditsText = includeCredits ? credits?.text ?? '' : ''
          const description = [withSources(uploadDescription(p.description, chapters), includeSources ? sources : ''), creditsText].filter(Boolean).join('\n\n')
          const { tags, dropped } = uploadTags(p.keywords ?? [])
          const warnings: string[] = []
          if (p.title.length > TITLE_MAX) warnings.push(`Title is ${p.title.length} characters; YouTube allows ${TITLE_MAX}.`)
          if (description.length > DESCRIPTION_MAX) warnings.push(`Description is ${description.length} characters; YouTube allows ${DESCRIPTION_MAX}.`)
          if (!chapters.length && hasGuessedTimestamps(p.description)) warnings.push('The description has timestamps guessed before the voiceover existed. Generate chapters above to replace them with real ones.')
          if (dropped.length) warnings.push(`${dropped.length} tag(s) left out to stay under 500 characters: ${dropped.join(', ')}`)
          return (
            <div className="card p-5 space-y-4">
              <div className="flex items-center justify-between flex-wrap gap-3">
                <div>
                  <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Upload Kit</h2>
                  <p className="text-xs text-gray-500 mt-0.5">Title, description and tags ready to paste into YouTube Studio</p>
                </div>
                <div className="flex items-center gap-2">
                  <button
                    className="btn-secondary text-sm"
                    onClick={() => copyText(`${p.title}\n\n${description}\n\nTags: ${tags.join(', ')}`, 'kit-all')}
                  >
                    {copied === 'kit-all' ? '✓ Copied' : 'Copy All'}
                  </button>
                  {p.status === 'done' && (
                    <button
                      className="btn-primary text-sm"
                      title="Video, captions, thumbnail, title, description, tags and a step-by-step README in one .zip"
                      onClick={() => downloadUploadPackage(p.id, { title: p.title, description, tags, warnings })}
                    >
                      Download package (.zip)
                    </button>
                  )}
                </div>
              </div>
              {warnings.length > 0 && (
                <ul className="bg-amber-950 border border-amber-800 rounded-lg px-4 py-3 text-amber-300 text-xs space-y-1 list-disc list-inside">
                  {warnings.map((w, i) => <li key={i}>{w}</li>)}
                </ul>
              )}
              <PromptBox label="Title" sublabel={`${p.title.length}/${TITLE_MAX}`} text={p.title} copyKey="kit-title" copied={copied} onCopy={copyText} />
              {sources && (
                <label className="flex items-center gap-2 text-xs text-gray-400">
                  <input type="checkbox" checked={includeSources} onChange={e => setIncludeSources(e.target.checked)} />
                  Add a Sources section from the research ({sources.split('\n').length - 1} link{sources.split('\n').length === 2 ? '' : 's'})
                </label>
              )}
              {credits?.text && (
                <label className="flex items-center gap-2 text-xs text-gray-400">
                  <input type="checkbox" checked={includeCredits} onChange={e => setIncludeCredits(e.target.checked)} />
                  Add image credits for stock and Wikimedia pictures ({credits.groups.reduce((n, g) => n + g.urls.length, 0)} link{credits.groups.reduce((n, g) => n + g.urls.length, 0) === 1 ? '' : 's'})
                </label>
              )}
              <PromptBox
                label="Description"
                sublabel={`${description.length}/${DESCRIPTION_MAX}${chapters.length ? ' · with real chapters' : ''}`}
                text={description}
                copyKey="kit-desc"
                copied={copied}
                onCopy={copyText}
              />
              <LinkCheck projectId={id!} text={description} />
              {tags.length > 0 && (
                <PromptBox
                  label="Tags"
                  sublabel={`${tags.length} tags · paste into the Tags field`}
                  text={tags.join(', ')}
                  copyKey="kit-tags"
                  copied={copied}
                  onCopy={copyText}
                />
              )}
            </div>
          )
        })()}

        {/* Feed preview — thumbnail and title at YouTube's sizes */}
        {p?.title && (
          <FeedPreview
            projectId={id!}
            title={p.title}
            variants={titleVariants.map(v => v.title)}
            duration={videoDuration || undefined}
          />
        )}

        {/* Performance — YouTube Studio numbers after publishing */}
        {p?.status === 'done' && <PerformanceCard project={p} onChange={setProject} />}

        {/* Engagement — pinned comment, Community post and poll */}
        {p?.script && (
          <div className="card p-5 space-y-4">
            <div className="flex items-center justify-between flex-wrap gap-3">
              <div>
                <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Comments & Community</h2>
                <p className="text-xs text-gray-500 mt-0.5">A pinned comment, launch-day Community post and poll to get viewers talking</p>
              </div>
              <button className="btn-primary text-sm" disabled={generatingEngagement} onClick={handleGenerateEngagement}>
                {generatingEngagement ? 'Generating...' : engagement ? 'Regenerate' : 'Generate'}
              </button>
            </div>
            {engagementError && <p className="text-red-400 text-sm">{engagementError}</p>}
            {generatingEngagement && <p className="text-gray-400 text-sm animate-pulse">Writing from the script...</p>}
            {engagement && (
              <>
                <PromptBox label="Pinned comment" sublabel="post it, then pin it" text={engagement.pinned_comment} copyKey="eng-pin" copied={copied} onCopy={copyText} />
                <PromptBox label="Community post" sublabel="launch day" text={engagement.community_post} copyKey="eng-post" copied={copied} onCopy={copyText} />
                {engagement.poll_question && (
                  <PromptBox
                    label="Poll"
                    sublabel={`${engagement.poll_options.length} options`}
                    text={[engagement.poll_question, ...engagement.poll_options.map(o => `• ${o}`)].join('\n')}
                    copyKey="eng-poll"
                    copied={copied}
                    onCopy={copyText}
                  />
                )}
              </>
            )}
          </div>
        )}

        {/* Blog Post — generate + publish to WordPress */}
        {p?.script && (
          <div className="card p-5 space-y-4">
            <div className="flex items-center justify-between flex-wrap gap-3">
              <div>
                <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Blog Post</h2>
                <p className="text-xs text-gray-500 mt-0.5">Adapts the script into an article and publishes it to WordPress</p>
              </div>
              <button className="btn-primary text-sm" disabled={generatingBlog} onClick={handleGenerateBlogPost}>
                {generatingBlog ? 'Generating...' : blogPost ? 'Regenerate' : 'Generate'}
              </button>
            </div>

            {blogError && <p className="text-red-400 text-sm">{blogError}</p>}
            {generatingBlog && <p className="text-gray-400 text-sm animate-pulse">Rewriting the script as an article...</p>}

            {blogPost && (
              <div className="space-y-3">
                <div className="bg-gray-900 rounded-lg px-4 py-3 border border-gray-700 space-y-1">
                  <p className="text-white font-semibold">{blogPost.title}</p>
                  <p className="text-gray-400 text-xs">{blogPost.excerpt}</p>
                  <div className="flex flex-wrap gap-1.5 pt-1">
                    {blogPost.categories?.map((c, i) => (
                      <span key={i} className="bg-blue-900/50 text-blue-300 text-xs px-2 py-0.5 rounded">{c}</span>
                    ))}
                    {blogPost.tags?.map((t, i) => (
                      <span key={i} className="bg-gray-800 text-gray-400 text-xs px-2 py-0.5 rounded">#{t}</span>
                    ))}
                  </div>
                </div>

                <details>
                  <summary className="text-xs text-gray-500 cursor-pointer hover:text-gray-300 select-none">
                    Preview article HTML ▸
                  </summary>
                  <div
                    className="mt-2 bg-gray-950 border border-gray-800 rounded-lg p-4 text-sm text-gray-300 leading-relaxed max-h-96 overflow-y-auto prose-sm"
                    dangerouslySetInnerHTML={{ __html: blogPost.content_html }}
                  />
                </details>

                {blogPost.published_url ? (
                  <div className="bg-green-950 border border-green-800 rounded-lg px-4 py-3 flex items-center justify-between">
                    <p className="text-green-300 text-sm">Published as {publishStatus}</p>
                    <a href={blogPost.published_url} target="_blank" rel="noopener noreferrer" className="text-green-400 text-sm underline">
                      View post ↗
                    </a>
                  </div>
                ) : (
                  <div className="flex items-center gap-2 flex-wrap">
                    <select
                      className="input text-sm w-auto"
                      value={publishStatus}
                      onChange={e => setPublishStatus(e.target.value as 'draft' | 'publish')}
                    >
                      <option value="draft">Save as draft</option>
                      <option value="publish">Publish live</option>
                    </select>
                    <button className="btn-secondary text-sm" disabled={publishingBlog} onClick={handlePublishBlogPost}>
                      {publishingBlog ? 'Publishing...' : 'Publish to WordPress'}
                    </button>
                  </div>
                )}
              </div>
            )}
          </div>
        )}

        {/* Shorts — vertical clips assembled from the script's short-form cuts */}
        {p?.shorts && p.shorts.length > 0 && (
          <div className="card p-5 space-y-4">
            <div className="flex items-center justify-between flex-wrap gap-3">
              <div>
                <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Shorts</h2>
                <p className="text-xs text-gray-500 mt-0.5">{p.shorts.length} short(s) generated with the script — voiceover + vertical clips + burnt-in subtitles</p>
              </div>
              <button className="btn-primary text-sm" disabled={assemblingShorts} onClick={handleAssembleShorts}>
                {assemblingShorts ? 'Assembling...' : p.short_paths?.length ? 'Re-assemble All' : 'Assemble All Shorts'}
              </button>
            </div>

            {p.shorts_status === 'error' && (
              <p className="text-red-400 text-sm">Shorts assembly failed — check the log below.</p>
            )}

            <div className="space-y-2">
              {p.shorts.map((s, i) => {
                const path = p.short_paths?.[i]
                return (
                  <div key={i} className="flex items-center gap-3 bg-gray-800 rounded-lg px-4 py-3">
                    <div className="flex-1 min-w-0">
                      <p className="text-white text-sm font-medium truncate">{s.title}</p>
                      <p className="text-gray-500 text-xs mt-0.5 truncate">{s.hook}</p>
                    </div>
                    {path ? (
                      <a href={api.downloadShortURL(id!, i)} download className="btn-secondary text-xs">
                        Download
                      </a>
                    ) : (
                      <span className="text-gray-600 text-xs">{assemblingShorts ? 'pending...' : 'not assembled'}</span>
                    )}
                  </div>
                )
              })}
            </div>
          </div>
        )}

        {/* Text Overlays */}
        <div className="card p-5 space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">
              Text Overlays
            </h2>
            <button className="btn-secondary text-xs" onClick={openNewOverlay}>+ Add Overlay</button>
          </div>

          {p?.overlays?.length === 0 && (
            <p className="text-gray-600 text-sm">No overlays. Add text that will be burned into the video at specific timestamps.</p>
          )}

          {p?.overlays?.map(ov => (
            <div key={ov.id} className="flex items-center gap-3 bg-gray-800 rounded-lg px-4 py-3">
              <div className="flex-1 min-w-0">
                <p className="text-white text-sm font-medium truncate">{ov.text}</p>
                <p className="text-gray-500 text-xs mt-0.5">
                  {ov.start_time}s – {ov.end_time}s · pos ({ov.x}%, {ov.y}%) · {ov.fontsize}px · {ov.color}
                </p>
              </div>
              <button className="text-xs text-gray-400 hover:text-white" onClick={() => openEditOverlay(ov)}>Edit</button>
              <button className="text-xs text-gray-400 hover:text-red-400" onClick={() => deleteOverlay(ov.id)}>Delete</button>
            </div>
          ))}

          {/* Inline overlay form */}
          {showOverlayForm && (
            <div className="bg-gray-800 rounded-xl p-5 border border-gray-700 space-y-4">
              <h3 className="text-sm font-semibold text-white">{editingOverlay ? 'Edit Overlay' : 'New Overlay'}</h3>
              <div>
                <label className="block text-xs text-gray-400 mb-1">Text</label>
                <input className="input text-sm" value={ovText} onChange={e => setOvText(e.target.value)} placeholder="Subscribe!" />
              </div>
              <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
                <div>
                  <label className="block text-xs text-gray-400 mb-1">X position (%)</label>
                  <input type="number" className="input text-sm" min={0} max={100} value={ovX} onChange={e => setOvX(Number(e.target.value))} />
                </div>
                <div>
                  <label className="block text-xs text-gray-400 mb-1">Y position (%)</label>
                  <input type="number" className="input text-sm" min={0} max={100} value={ovY} onChange={e => setOvY(Number(e.target.value))} />
                </div>
                <div>
                  <label className="block text-xs text-gray-400 mb-1">Start (sec)</label>
                  <input type="number" className="input text-sm" min={0} value={ovStart} onChange={e => setOvStart(Number(e.target.value))} />
                </div>
                <div>
                  <label className="block text-xs text-gray-400 mb-1">End (sec)</label>
                  <input type="number" className="input text-sm" min={0} value={ovEnd} onChange={e => setOvEnd(Number(e.target.value))} />
                </div>
                <div>
                  <label className="block text-xs text-gray-400 mb-1">Font size (px)</label>
                  <input type="number" className="input text-sm" min={12} max={200} value={ovSize} onChange={e => setOvSize(Number(e.target.value))} />
                </div>
                <div>
                  <label className="block text-xs text-gray-400 mb-1">Color</label>
                  <select className="input text-sm" value={ovColor} onChange={e => setOvColor(e.target.value)}>
                    {['white','yellow','#FF4444','#00FF00','#00CCFF','#FF9900','#FF00CC'].map(c => (
                      <option key={c} value={c}>{c}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="block text-xs text-gray-400 mb-1">BG opacity</label>
                  <input type="number" className="input text-sm" min={0} max={1} step={0.1} value={ovBg} onChange={e => setOvBg(Number(e.target.value))} />
                </div>
                <div className="flex items-end">
                  <label className="flex items-center gap-2 text-sm text-gray-300 cursor-pointer">
                    <input type="checkbox" checked={ovBold} onChange={e => setOvBold(e.target.checked)} className="rounded" />
                    Bold
                  </label>
                </div>
              </div>
              <div className="flex gap-2 pt-1">
                <button className="btn-primary text-sm" disabled={savingOv || !ovText.trim()} onClick={saveOverlay}>
                  {savingOv ? 'Saving...' : 'Save Overlay'}
                </button>
                <button className="btn-secondary text-sm" onClick={() => setShowOverlayForm(false)}>Cancel</button>
              </div>
            </div>
          )}
        </div>

        {/* Assembly controls */}
        <div className="card p-5 space-y-4">
          <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Assemble Video</h2>

          {missing.length > 0 && (
            <div className="bg-amber-950 border border-amber-800 rounded-lg px-4 py-3 text-sm text-amber-200 space-y-2">
              <p>
                {missing.length} cue{missing.length === 1 ? ' has' : 's have'} picked clips that are no longer on disk.
                {missing.some(m => m.left === 0) && ' Cues with nothing left get an automatic clip or a black screen.'}
              </p>
              <div className="flex flex-wrap gap-1.5">
                {missing.map(m => (
                  <button
                    key={m.cue}
                    className={`text-xs px-2 py-0.5 rounded ${m.left === 0 ? 'bg-red-900 text-red-200 hover:bg-red-800' : 'bg-amber-900 text-amber-200 hover:bg-amber-800'}`}
                    title={`${m.keyword ? m.keyword + ' · ' : ''}missing: ${m.missing.join(', ')}`}
                    onClick={() => navigate(`/projects/${id}/cues?cue=${m.cue + 1}`)}
                  >
                    Cue {m.cue + 1} · {m.missing.length} missing{m.left ? `, ${m.left} left` : ''}
                  </button>
                ))}
              </div>
            </div>
          )}

          <PictureCheckBar report={pictures} onCue={cue => navigate(`/projects/${id}/cues?cue=${cue + 1}`)} />

          {credits && credits.risky.length > 0 && (() => {
            const agency = credits.risky.filter(r => r.licence === 'agency').length
            const unknown = credits.risky.length - agency
            return (
              <div className="bg-red-950 border border-red-900 rounded-lg px-4 py-3 text-sm text-red-200 space-y-2">
                <p>
                  {credits.risky.length} of {credits.total} pictures may not be yours to use
                  {agency > 0 && <> · <strong>{agency}</strong> from a stock agency (watermarked or paid)</>}
                  {unknown > 0 && <> · {unknown} from web search with an unknown licence</>}.
                  {' '}Swap them for stock, Wikimedia or AI images to avoid copyright claims.
                </p>
                <div className="flex flex-wrap gap-1.5">
                  {credits.risky.map((r, i) => (
                    <button
                      key={`${r.cue}-${i}`}
                      className={`text-xs px-2 py-0.5 rounded ${r.licence === 'agency' ? 'bg-red-800 text-red-100 hover:bg-red-700' : 'bg-red-900/60 text-red-200 hover:bg-red-900'}`}
                      title={r.url || 'no source link saved'}
                      onClick={() => navigate(`/projects/${id}/cues?cue=${r.cue + 1}`)}
                    >
                      Cue {r.cue + 1}{r.host ? ` · ${r.host}` : ''}
                    </button>
                  ))}
                </div>
              </div>
            )
          })()}

          <div className="flex flex-wrap gap-3">
            {/* Generate voice button */}
            {(p?.status === 'script_done' || p?.status === 'pending') && (
              <button
                className="btn-secondary"
                disabled={isRunning}
                onClick={handleVoice}
              >
                1. Generate Voiceover
              </button>
            )}

            {/* Assemble button */}
            <button
              className="btn-primary"
              disabled={isRunning || p?.status === 'pending' || p?.status === 'generating'}
              onClick={handleAssemble}
            >
              {p?.status === 'voice_done' ? '2. Assemble Video' : 'Assemble (with voiceover)'}
            </button>
          </div>

          {p?.status === 'done' && (
            <div className="space-y-3">
              <div className="bg-green-950 border border-green-800 rounded-lg px-4 py-3 flex items-center justify-between">
                <div>
                  <p className="text-green-300 font-semibold">Video is ready!</p>
                  <p className="text-green-500 text-xs mt-0.5">{p.video_path}</p>
                </div>
                <div className="flex items-center gap-2">
                  <a href={api.captionsURL(id!)} download className="btn-secondary text-sm" title="Subtitles for YouTube upload">
                    Captions .srt
                  </a>
                  <a href={api.downloadURL(id!)} download className="btn-primary text-sm">
                    Download .mp4
                  </a>
                </div>
              </div>
              <LoudnessBar
                report={loudness}
                fixing={fixingLoudness}
                error={loudnessError}
                onFix={handleFixLoudness}
              />
              <ScreenCheckBar report={screen} onCue={cue => navigate(`/projects/${id}/cues?cue=${cue + 1}`)} />
              <EndScreenBar projectId={id!} version={videoVersion} onChanged={() => setVideoVersion(v => v + 1)} />
              <video
                key={`${id}-${videoVersion}`}
                ref={playerRef}
                className="w-full rounded-lg border border-gray-700"
                controls
                preload="metadata"
                src={api.streamURL(id!) + (videoVersion ? `?v=${videoVersion}` : '')}
                onLoadedMetadata={e => setVideoDuration(e.currentTarget.duration || 0)}
              />
              <ShortCutter projectId={id!} playerRef={playerRef} chapters={chapters} version={videoVersion} />
            </div>
          )}

          {p?.status === 'error' && (
            <div className="bg-red-950 border border-red-800 rounded-lg px-4 py-3">
              <p className="text-red-300 font-semibold">Assembly failed</p>
              <p className="text-red-400 text-xs mt-1">Check the log below for details.</p>
            </div>
          )}

          {/* Status log */}
          {(log.length > 0 || isRunning) && (
            <div className="bg-gray-950 border border-gray-800 rounded-lg p-4 max-h-72 overflow-y-auto font-mono text-xs text-gray-400 space-y-0.5">
              {isRunning && <p className="text-yellow-400 animate-pulse">● Running...</p>}
              {log.map((line, i) => <p key={i}>{line}</p>)}
              <div ref={logEndRef} />
            </div>
          )}
        </div>

        {/* Opening check — the first 30 seconds */}
        {id && <OpeningCheck projectId={id} version={`${project?.status}-${videoVersion}`} onCue={cue => navigate(`/projects/${id}/cues?cue=${cue + 1}`)} />}

        {/* Cue overview table */}
        <div className="card overflow-hidden">
          <div className="px-5 py-3 border-b border-gray-800">
            <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">Cue Overview</h2>
            {pacing?.available && (
              <p className={`text-xs mt-1 ${pacing.slow ? 'text-amber-300' : 'text-gray-500'}`}>
                {pacing.slow
                  ? `${pacing.slow} cue${pacing.slow === 1 ? ' holds' : 's hold'} a picture for more than 12 seconds. Add up to 3 pictures to those cues to keep the video moving.`
                  : `Every picture changes within 12 seconds across the ${Math.round(pacing.total)}s voiceover.`}
              </p>
            )}
          </div>
          <div className="overflow-x-auto">
            <table className="w-full text-xs">
              <thead>
                <tr className="border-b border-gray-800 text-gray-500 text-left">
                  <th className="px-4 py-2">#</th>
                  <th className="px-4 py-2">Keyword</th>
                  <th className="px-4 py-2">Type</th>
                  <th className="px-4 py-2">Selected</th>
                  {pacing?.available && <th className="px-4 py-2 text-right">On screen</th>}
                </tr>
              </thead>
              <tbody>
                {p?.cues?.map((c, i) => (
                  <tr
                    key={i}
                    className="border-b border-gray-800/50 hover:bg-gray-800/30 cursor-pointer"
                    onClick={() => navigate(`/projects/${id}/cues?cue=${i + 1}`)}
                  >
                    <td className="px-4 py-2 text-gray-500">{i+1}</td>
                    <td className="px-4 py-2 text-gray-300 max-w-xs truncate">{c.keyword}</td>
                    <td className="px-4 py-2 text-gray-500">{c.visual_type || '—'}</td>
                    <td className="px-4 py-2">
                      {c.selected_clip_path ? (
                        <span className="text-green-400">✓ {c.selected_source}</span>
                      ) : (
                        <span className="text-gray-600">auto-download</span>
                      )}
                    </td>
                    {pacing?.available && (() => {
                      const pace = pacing.cues[i]
                      if (!pace) return <td className="px-4 py-2" />
                      return (
                        <td
                          className={`px-4 py-2 text-right whitespace-nowrap ${pace.slow ? 'text-amber-300 font-semibold' : 'text-gray-400'}`}
                          title={`${pace.pictures} picture${pace.pictures === 1 ? '' : 's'}, ${pace.per_picture}s each`}
                        >
                          {pace.seconds}s{pace.pictures > 1 ? ` · ${pace.per_picture}s each` : ''}{pace.slow ? ' ⚠' : ''}
                        </td>
                      )
                    })()}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

      </main>
    </div>
  )
}

function PromptBox({
  label, sublabel, text, copyKey, copied, onCopy,
}: {
  label: string
  sublabel: string
  text: string
  copyKey: string
  copied: string
  onCopy: (text: string, key: string) => void
}) {
  return (
    <div className="space-y-1">
      <div className="flex items-center justify-between">
        <div>
          <span className="text-xs font-semibold text-gray-300">{label}</span>
          <span className="text-xs text-gray-600 ml-2">{sublabel}</span>
        </div>
        <button
          onClick={() => onCopy(text, copyKey)}
          className="text-xs px-2 py-0.5 rounded bg-gray-800 hover:bg-gray-700 text-gray-400 hover:text-white transition-colors"
        >
          {copied === copyKey ? '✓ Copied' : 'Copy'}
        </button>
      </div>
      <div
        className="bg-gray-950 border border-gray-800 rounded-lg p-3 text-xs text-gray-300 leading-relaxed whitespace-pre-wrap cursor-pointer hover:border-gray-600 transition-colors select-all"
        onClick={() => onCopy(text, copyKey)}
      >
        {text}
      </div>
    </div>
  )
}

function LoudnessBar({ report, fixing, error, onFix }: {
  report: LoudnessReport | null
  fixing: boolean
  error: string
  onFix: () => void
}) {
  if (!report) {
    return <p className="text-xs text-gray-500">Measuring audio loudness…</p>
  }
  if (!report.available) {
    return report.error ? <p className="text-xs text-red-400">Could not measure loudness: {report.error}</p> : null
  }
  const lufs = report.integrated.toFixed(1)
  const gap = Math.abs(report.integrated - report.target).toFixed(1)
  const ok = report.verdict === 'ok'
  const message = {
    ok: `Audio is at ${lufs} LUFS, peaks ${report.true_peak.toFixed(1)} dBTP. That matches YouTube's ${report.target} LUFS playback level.`,
    quiet: `Audio is too quiet: ${lufs} LUFS. YouTube plays at ${report.target} LUFS and never turns quiet videos up, so this will sound about ${gap} dB quieter than other videos.`,
    loud: `Audio is loud: ${lufs} LUFS. YouTube will turn it down by about ${gap} dB, and the loudest parts may distort.`,
    peaks: `Audio peaks reach ${report.true_peak.toFixed(1)} dBTP, so loud parts may crackle after YouTube re-encodes the video.`,
  }[report.verdict]
  return (
    <div className={`rounded-lg px-4 py-3 flex items-center justify-between gap-4 border ${ok ? 'bg-gray-900 border-gray-800' : 'bg-amber-950 border-amber-800'}`}>
      <div>
        <p className={`text-sm ${ok ? 'text-gray-300' : 'text-amber-200'}`}>{message}</p>
        {error && <p className="text-xs text-red-400 mt-1">{error}</p>}
      </div>
      {!ok && (
        <button className="btn-primary text-sm whitespace-nowrap" disabled={fixing} onClick={onFix}>
          {fixing ? 'Levelling… (about a minute)' : `Level audio to ${report.target} LUFS`}
        </button>
      )}
    </div>
  )
}

function PictureCheckBar({ report, onCue }: { report: PictureReport | null; onCue: (cue: number) => void }) {
  if (!report || (!report.broken.length && !report.duplicates.length)) return null
  const groupLabel = (g: PictureUse[]) => {
    const cues = [...new Set(g.map(u => u.cue + 1))]
    return cues.length === 1 ? `Cue ${cues[0]} ×${g.length}` : `Cues ${cues.join(', ')}`
  }
  return (
    <div className="bg-amber-950 border border-amber-800 rounded-lg px-4 py-3 text-sm text-amber-200 space-y-2" data-testid="picture-check">
      {report.broken.length > 0 && (
        <>
          <p className="text-red-300">
            {report.broken.length === 1
              ? '1 picked file is not a picture (usually a blocked download saved as a web page). It shows as a black screen in the video. Pick another picture for this cue.'
              : `${report.broken.length} picked files are not pictures (usually blocked downloads saved as web pages). They show as black screens in the video. Pick other pictures for these cues.`}
          </p>
          <div className="flex flex-wrap gap-1.5">
            {report.broken.map(b => (
              <button key={`${b.cue}-${b.file}`} className="text-xs px-2 py-0.5 rounded bg-red-900 text-red-200 hover:bg-red-800" title={b.file} onClick={() => onCue(b.cue)}>
                Cue {b.cue + 1} · {b.file}
              </button>
            ))}
          </div>
        </>
      )}
      {report.duplicates.length > 0 && (
        <>
          <p>
            The same picture is used more than once in {report.duplicates.length} place{report.duplicates.length === 1 ? '' : 's'}, even where it came from different links. Repeats make the video feel padded. Swap one copy for a new picture.
          </p>
          <div className="flex flex-wrap gap-1.5">
            {report.duplicates.map(g => (
              <button
                key={g.map(u => `${u.cue}-${u.file}`).join('|')}
                className="text-xs px-2 py-0.5 rounded bg-amber-900 text-amber-200 hover:bg-amber-800"
                title={g.map(u => `Cue ${u.cue + 1}: ${u.file}`).join('\n')}
                onClick={() => onCue(g[g.length - 1].cue)}
              >
                {groupLabel(g)}
              </button>
            ))}
          </div>
        </>
      )}
    </div>
  )
}

function clock(t: number) {
  const s = Math.floor(t)
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}

function ScreenCheckBar({ report, onCue }: { report: ScreenReport | null; onCue: (cue: number) => void }) {
  if (!report) {
    return <p className="text-xs text-gray-500">Scanning the video for black screens and dead air…</p>
  }
  if (!report.available) {
    return report.error ? <p className="text-xs text-red-400">Could not scan the video: {report.error}</p> : null
  }
  const issues = [
    ...report.black.map(i => ({ ...i, kind: 'Black screen' })),
    ...report.silence.map(i => ({ ...i, kind: 'Dead air' })),
  ].sort((a, b) => a.start - b.start)
  if (!issues.length) {
    return <p className="text-xs text-gray-500">No black screens or silent gaps found in the video.</p>
  }
  const parts = [
    report.black.length && `${report.black.length} black screen${report.black.length === 1 ? '' : 's'}`,
    report.silence.length && `${report.silence.length} silent gap${report.silence.length === 1 ? '' : 's'} of 2.5s or more`,
  ].filter(Boolean).join(' and ')
  return (
    <div className="rounded-lg px-4 py-3 border bg-red-950 border-red-800">
      <p className="text-sm text-red-200">
        Found {parts}. Viewers often click away at these points. Re-pick the cue and assemble again.
      </p>
      <div className="flex flex-wrap gap-2 mt-2">
        {issues.map(i => (
          <button
            key={`${i.kind}-${i.start}`}
            className="text-xs px-2 py-1 rounded bg-red-900 text-red-100 hover:bg-red-800 disabled:cursor-default"
            disabled={i.cue < 0}
            onClick={() => onCue(i.cue)}
            title={i.cue < 0 ? undefined : `Open cue ${i.cue + 1} in the picker`}
          >
            {i.kind} {clock(i.start)}–{clock(i.end)} ({(i.end - i.start).toFixed(1)}s){i.cue >= 0 ? ` · Cue ${i.cue + 1}` : ''}
          </button>
        ))}
      </div>
    </div>
  )
}

function downloadUploadPackage(id: string, kit: { title: string; description: string; tags: string[]; warnings: string[] }) {
  const form = document.createElement('form')
  form.method = 'POST'
  form.action = api.uploadPackageURL(id)
  const input = document.createElement('input')
  input.type = 'hidden'
  input.name = 'kit'
  input.value = JSON.stringify(kit)
  form.appendChild(input)
  document.body.appendChild(form)
  form.submit()
  form.remove()
}
