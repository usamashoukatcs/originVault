import { useEffect, useLayoutEffect, useState, type ReactElement } from 'react'
import { api } from '../api'

// Approximate sizes of YouTube's own layouts, so the preview cuts titles where
// YouTube does. Titles get two lines everywhere.
const PLACES = [
  { key: 'home', label: 'Home feed', thumb: [360, 202], titleWidth: 300, font: 16, line: 22, radius: 12 },
  { key: 'search', label: 'Search results', thumb: [320, 180], titleWidth: 400, font: 18, line: 26, radius: 12 },
  { key: 'suggested', label: 'Suggested (next to a video)', thumb: [168, 94], titleWidth: 220, font: 14, line: 20, radius: 8 },
  { key: 'mobile', label: 'Phone', thumb: [390, 219], titleWidth: 306, font: 14, line: 20, radius: 0 },
] as const
type PlaceKey = typeof PLACES[number]['key']

const FONT = 'Roboto, Arial, sans-serif'

export function formatDuration(seconds: number): string {
  const s = Math.max(0, Math.round(seconds))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const sec = String(s % 60).padStart(2, '0')
  return h ? `${h}:${String(m).padStart(2, '0')}:${sec}` : `${m}:${sec}`
}

// The longest run of whole words that fits in the given lines, with "…"
// added the way YouTube does when the title is cut.
function visibleTitle(title: string, width: number, font: number, line: number, lines = 2): string {
  const probe = document.createElement('div')
  Object.assign(probe.style, {
    position: 'absolute', visibility: 'hidden', left: '-9999px', top: '0',
    width: `${width}px`, fontFamily: FONT, fontSize: `${font}px`, lineHeight: `${line}px`, fontWeight: '500',
    whiteSpace: 'normal', overflowWrap: 'break-word',
  })
  document.body.appendChild(probe)
  const fits = (text: string) => { probe.textContent = text; return probe.offsetHeight <= line * lines + 1 }
  try {
    if (fits(title)) return title
    const words = title.split(/\s+/)
    let lo = 0, hi = words.length - 1
    while (lo < hi) {
      const mid = Math.ceil((lo + hi) / 2)
      if (fits(words.slice(0, mid).join(' ') + '…')) lo = mid
      else hi = mid - 1
    }
    return words.slice(0, lo).join(' ')
  } finally {
    probe.remove()
  }
}

export default function FeedPreview({ projectId, title, variants, duration }: {
  projectId: string
  title: string
  variants: string[]
  duration?: number
}) {
  const [text, setText] = useState(title)
  const [dark, setDark] = useState(true)
  const [img, setImg] = useState<{ url: string; w: number; h: number } | null>(null)
  const [imgMissing, setImgMissing] = useState(false)
  const [cut, setCut] = useState<Record<PlaceKey, string>>({} as Record<PlaceKey, string>)

  useEffect(() => { setText(title) }, [title])

  useEffect(() => {
    const url = `${api.thumbnailImageURL(projectId)}?t=${Date.now()}`
    const probe = new Image()
    probe.onload = () => { setImg({ url, w: probe.naturalWidth, h: probe.naturalHeight }); setImgMissing(false) }
    probe.onerror = () => { setImg(null); setImgMissing(true) }
    probe.src = url
  }, [projectId])

  useLayoutEffect(() => {
    const out = {} as Record<PlaceKey, string>
    for (const p of PLACES) out[p.key] = visibleTitle(text.trim(), p.titleWidth, p.font, p.line)
    setCut(out)
  }, [text])

  const shown = text.trim()
  const cutPlaces = PLACES.filter(p => cut[p.key] !== undefined && cut[p.key] !== shown)
  const shortest = cutPlaces.length ? Math.min(...cutPlaces.map(p => cut[p.key].length)) : shown.length
  const ratio = img ? img.w / img.h : 16 / 9
  const offRatio = img && Math.abs(ratio - 16 / 9) > 0.03
  const choices = [...new Set([title, ...variants].filter(Boolean))]

  const theme = dark
    ? { bg: '#0f0f0f', text: '#f1f1f1', meta: '#aaaaaa', placeholder: '#272727' }
    : { bg: '#ffffff', text: '#0f0f0f', meta: '#606060', placeholder: '#e5e5e5' }

  const thumb = (w: number, h: number, radius: number) => (
    <div style={{ width: w, height: h, borderRadius: radius, background: theme.placeholder, position: 'relative', overflow: 'hidden', flexShrink: 0 }}>
      {img && <img src={img.url} alt="" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />}
      {duration ? (
        <span style={{ position: 'absolute', right: 4, bottom: 4, background: 'rgba(0,0,0,0.8)', color: '#fff', fontFamily: FONT, fontSize: w < 200 ? 11 : 12, fontWeight: 500, lineHeight: '18px', padding: '0 4px', borderRadius: 4 }}>
          {formatDuration(duration)}
        </span>
      ) : null}
    </div>
  )
  const titleEl = (p: typeof PLACES[number]) => (
    <div
      data-place={p.key}
      title={shown}
      style={{
        width: p.titleWidth, color: theme.text, fontFamily: FONT, fontSize: p.font, lineHeight: `${p.line}px`, fontWeight: 500,
        display: '-webkit-box', WebkitLineClamp: 2, WebkitBoxOrient: 'vertical', overflow: 'hidden', overflowWrap: 'break-word',
      }}
    >
      {shown}
    </div>
  )
  const meta = (size: number) => (
    <div style={{ color: theme.meta, fontFamily: FONT, fontSize: size, lineHeight: '18px', marginTop: 4 }}>OriginVault · 1.2K views · 1 day ago</div>
  )
  const avatar = (size: number) => (
    <div style={{ width: size, height: size, borderRadius: '50%', background: '#4f46e5', color: '#fff', fontFamily: FONT, fontSize: size * 0.38, fontWeight: 700, display: 'flex', alignItems: 'center', justifyContent: 'center', flexShrink: 0 }}>OV</div>
  )

  const layouts: Record<PlaceKey, (p: typeof PLACES[number]) => ReactElement> = {
    home: p => (
      <div style={{ width: p.thumb[0] }}>
        {thumb(p.thumb[0], p.thumb[1], p.radius)}
        <div style={{ display: 'flex', gap: 12, marginTop: 12 }}>{avatar(36)}<div>{titleEl(p)}{meta(14)}</div></div>
      </div>
    ),
    search: p => (
      <div style={{ display: 'flex', gap: 16 }}>
        {thumb(p.thumb[0], p.thumb[1], p.radius)}
        <div>{titleEl(p)}{meta(12)}<div style={{ display: 'flex', alignItems: 'center', gap: 8, marginTop: 10 }}>{avatar(24)}<span style={{ color: theme.meta, fontFamily: FONT, fontSize: 12 }}>OriginVault</span></div></div>
      </div>
    ),
    suggested: p => (
      <div style={{ display: 'flex', gap: 8 }}>
        {thumb(p.thumb[0], p.thumb[1], p.radius)}
        <div>{titleEl(p)}{meta(12)}</div>
      </div>
    ),
    mobile: p => (
      <div style={{ width: p.thumb[0], border: `1px solid ${theme.placeholder}`, borderRadius: 16, overflow: 'hidden', paddingBottom: 12 }}>
        {thumb(p.thumb[0], p.thumb[1], p.radius)}
        <div style={{ display: 'flex', gap: 12, marginTop: 12, padding: '0 12px' }}>{avatar(36)}<div>{titleEl(p)}{meta(12)}</div></div>
      </div>
    ),
  }

  return (
    <div className="card p-5 space-y-4" data-testid="feed-preview">
      <div className="flex items-center justify-between flex-wrap gap-3">
        <div>
          <h2 className="text-sm font-semibold text-gray-300 uppercase tracking-wider">How It Looks on YouTube</h2>
          <p className="text-xs text-gray-500 mt-0.5">The thumbnail and title at the sizes YouTube shows them, with the title cut where YouTube cuts it</p>
        </div>
        <div className="flex items-center gap-1 text-xs">
          <button className={`px-2 py-1 rounded ${dark ? 'bg-gray-700 text-white' : 'bg-gray-900 text-gray-400'}`} onClick={() => setDark(true)}>Dark</button>
          <button className={`px-2 py-1 rounded ${!dark ? 'bg-gray-700 text-white' : 'bg-gray-900 text-gray-400'}`} onClick={() => setDark(false)}>Light</button>
        </div>
      </div>

      <div className="space-y-2">
        {choices.length > 1 && (
          <div className="flex flex-wrap gap-1">
            {choices.map((c, i) => (
              <button
                key={c}
                className={`text-xs px-2 py-0.5 rounded max-w-[260px] truncate ${c === shown ? 'bg-indigo-700 text-white' : 'bg-gray-800 text-gray-400 hover:text-white'}`}
                title={c}
                onClick={() => setText(c)}
              >
                {i === 0 ? 'Current title' : `Variant ${i}`}
              </button>
            ))}
          </div>
        )}
        <input
          className="input w-full text-sm"
          value={text}
          maxLength={100}
          onChange={e => setText(e.target.value)}
          aria-label="Title to preview"
          placeholder="Type a title to try it"
        />
        <p className="text-xs text-gray-500">Only changes the preview. Use the Title box above to save a title.</p>
      </div>

      <ul className="text-xs space-y-1" data-testid="feed-notes">
        {shown && (cutPlaces.length === 0
          ? <li className="text-green-400">The whole title shows in every place.</li>
          : <li className="text-amber-300">
              Cut in {cutPlaces.length} of {PLACES.length} places. Only the first {shortest} characters show everywhere:
              {' '}<span className="text-white">“{shown.slice(0, shortest)}…”</span>. Keep the hook in that part.
            </li>)}
        {imgMissing && <li className="text-amber-300">No thumbnail.jpg or thumbnail.png in the project folder yet, so a grey box stands in for it.</li>}
        {offRatio && img && <li className="text-amber-300">The thumbnail is {img.w}x{img.h}, not 16:9, so YouTube crops or letterboxes it. 1280x720 fits exactly.</li>}
        {img && !offRatio && img.w < 1280 && <li className="text-gray-400">The thumbnail is {img.w}x{img.h}; 1280x720 looks sharper on large screens.</li>}
        {duration ? <li className="text-gray-400">Check that nothing important sits under the {formatDuration(duration)} time in the bottom-right corner.</li> : null}
      </ul>

      <div className="rounded-lg p-5 space-y-6 overflow-x-auto" style={{ background: theme.bg }}>
        {PLACES.map(p => (
          <div key={p.key} data-preview={p.key}>
            <div style={{ color: theme.meta, fontFamily: FONT, fontSize: 11, textTransform: 'uppercase', letterSpacing: 0.5, marginBottom: 8 }}>
              {p.label}
              {cut[p.key] !== undefined && cut[p.key] !== shown && shown && (
                <span data-cut style={{ textTransform: 'none', letterSpacing: 0, marginLeft: 8, color: '#f59e0b' }}>
                  hides “{shown.slice(cut[p.key].length).trim()}”
                </span>
              )}
            </div>
            {layouts[p.key](p)}
          </div>
        ))}
      </div>
    </div>
  )
}
