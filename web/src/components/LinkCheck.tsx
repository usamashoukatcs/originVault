import { useEffect, useState } from 'react'
import { api } from '../api'
import type { LinkReport } from '../types'

const LINK_RE = /https?:\/\/[^\s<>"'`]+/g

export function countLinks(text: string): number {
  return new Set(text.match(LINK_RE) ?? []).size
}

export default function LinkCheck({ projectId, text }: { projectId: string; text: string }) {
  const [report, setReport] = useState<LinkReport | null>(null)
  const [checking, setChecking] = useState(false)
  const [error, setError] = useState('')
  const count = countLinks(text)

  useEffect(() => {
    setReport(null)
    setError('')
  }, [text])

  if (!count) return null

  async function run() {
    setChecking(true)
    setError('')
    try {
      setReport(await api.checkLinks(projectId, text))
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Could not check the links')
    } finally {
      setChecking(false)
    }
  }

  const problems = report?.links.filter(l => l.status !== 'ok') ?? []
  const ok = report ? report.links.length - problems.length : 0

  return (
    <div className="space-y-2" data-testid="link-check">
      <div className="flex items-center gap-3 flex-wrap">
        <button className="btn-secondary text-xs" disabled={checking} onClick={run}>
          {checking ? `Checking ${count} link${count === 1 ? '' : 's'}…` : `Check ${count} link${count === 1 ? '' : 's'} in the description`}
        </button>
        {report && (
          <span className={`text-xs ${report.broken ? 'text-red-400' : report.unsure ? 'text-amber-300' : 'text-green-400'}`}>
            {report.broken
              ? `${report.broken} broken link${report.broken === 1 ? '' : 's'}: fix or remove ${report.broken === 1 ? 'it' : 'them'} before publishing.`
              : report.unsure
                ? `No broken links. ${report.unsure} site${report.unsure === 1 ? '' : 's'} would not let the check in. Open ${report.unsure === 1 ? 'it' : 'them'} to be sure.`
                : `All ${ok} links work.`}
            {report.skipped > 0 && ` ${report.skipped} more not checked.`}
          </span>
        )}
      </div>
      {error && <p className="text-xs text-red-400">{error}</p>}
      {problems.length > 0 && (
        <ul className="text-xs space-y-1">
          {problems.map(l => (
            <li key={l.url} className="flex gap-2 items-baseline">
              <span className={`shrink-0 px-1.5 rounded ${l.status === 'broken' ? 'bg-red-900 text-red-200' : 'bg-amber-900 text-amber-200'}`}>
                {l.status === 'broken' ? 'Broken' : 'Check'}
              </span>
              <a className="text-gray-300 hover:underline break-all" href={l.url} target="_blank" rel="noreferrer">{l.url}</a>
              <span className="text-gray-500 shrink-0">{l.detail}</span>
            </li>
          ))}
          {ok > 0 && <li className="text-gray-500">{ok} other link{ok === 1 ? '' : 's'} work.</li>}
        </ul>
      )}
    </div>
  )
}
