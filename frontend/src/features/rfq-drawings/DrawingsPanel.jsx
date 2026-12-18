import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { RequestError } from '../../components/WorkspaceContent.jsx'
import { useToast } from '../../components/toast-context.js'
import { displayDateTime } from '../../services/dates.js'
import {
  getRFQDrawingDownloadUrl,
  listRFQDrawings,
  uploadRFQDrawing,
} from '../../services/api.js'

const MAX_BYTES = 10 * 1024 * 1024
const ACCEPT = '.pdf,.png,.jpg,.jpeg,.dwg,.dxf,.step,.stp,.zip'

function formatSize(bytes) {
  if (!bytes) return ''
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

// Group revisions under their drawing name, newest revision first.
function groupDrawings(drawings) {
  const groups = new Map()
  for (const drawing of drawings) {
    const key = drawing.drawing_key || drawing.name || String(drawing.id)
    if (!groups.has(key)) groups.set(key, [])
    groups.get(key).push(drawing)
  }
  return [...groups.values()].map((revisions) =>
    revisions.sort((a, b) => (b.revision || 0) - (a.revision || 0)),
  )
}

export default function DrawingsPanel({ rfqId, canUpload, userId, embedded = false, locked = false }) {
  const client = useQueryClient()
  const notify = useToast()
  const [name, setName] = useState('')
  const [note, setNote] = useState('')
  const [file, setFile] = useState(null)
  const [formError, setFormError] = useState('')
  const [downloadingId, setDownloadingId] = useState(null)

  // Scoped to the signed-in user so a shared tab never serves one
  // account's cached drawings to another.
  const drawingsKey = ['rfq-drawings', userId, String(rfqId)]
  const drawings = useQuery({
    queryKey: drawingsKey,
    queryFn: () => listRFQDrawings(rfqId),
  })

  const upload = useMutation({
    mutationFn: () => uploadRFQDrawing(rfqId, file, name.trim(), note.trim()),
    onSuccess: async (saved) => {
      notify(`Drawing uploaded as revision ${saved.revision}.`)
      setName('')
      setNote('')
      setFile(null)
      await client.invalidateQueries({ queryKey: drawingsKey })
    },
  })

  function submit(event) {
    event.preventDefault()
    setFormError('')
    if (!name.trim()) return setFormError('Give the drawing a name.')
    if (!file) return setFormError('Choose a file to upload.')
    if (file.size > MAX_BYTES) return setFormError('File is larger than 10 MB.')
    upload.mutate()
  }

  async function download(drawing) {
    setDownloadingId(drawing.id)
    try {
      const { download_url: url } = await getRFQDrawingDownloadUrl(rfqId, drawing.id)
      window.open(url, '_blank', 'noopener')
    } catch (error) {
      setFormError(error.message)
    } finally {
      setDownloadingId(null)
    }
  }

  const groups = groupDrawings(drawings.data?.drawings || drawings.data || [])
  const Heading = embedded ? 'h3' : 'h2'
  const GroupHeading = embedded ? 'h4' : 'h3'

  return (
    <section
      aria-label="Technical drawings"
      className={embedded ? 'mt-4' : 'rounded-2xl border border-line bg-white p-6'}
    >
      <Heading className={`${embedded ? 'text-lg' : 'text-xl'} font-semibold text-navy`}>
        Technical drawings
      </Heading>
      <p className="mt-1 text-sm text-muted">
        {canUpload
          ? 'Upload a drawing for suppliers to quote against. Reusing a name adds the next revision.'
          : locked
            ? 'This RFQ is no longer draft or open, so its drawings are locked. Download links stay valid for 15 minutes.'
            : 'Drawings attached to this RFQ. Download links stay valid for 15 minutes.'}
      </p>

      <RequestError error={drawings.error || upload.error} />
      {formError && <p role="alert" className="mt-3 text-sm font-medium text-red-700">{formError}</p>}

      {canUpload && (
        <form onSubmit={submit} className="mt-5 grid gap-4 rounded-xl bg-cloud p-4 sm:grid-cols-2">
          <label className="grid gap-1 text-sm font-medium text-navy">
            Drawing name
            <input
              className="rounded-lg border border-line bg-white px-3 py-2 font-normal text-ink"
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder="Mounting bracket drawing"
            />
          </label>
          <label className="grid gap-1 text-sm font-medium text-navy">
            Revision note
            <input
              className="rounded-lg border border-line bg-white px-3 py-2 font-normal text-ink"
              value={note}
              onChange={(event) => setNote(event.target.value)}
              placeholder="What changed in this revision"
            />
          </label>
          <label className="grid gap-1 text-sm font-medium text-navy sm:col-span-2">
            File
            <input
              type="file"
              accept={ACCEPT}
              className="rounded-lg border border-line bg-white px-3 py-2 font-normal text-ink"
              onChange={(event) => setFile(event.target.files?.[0] || null)}
            />
            <span className="font-normal text-muted">PDF, PNG, JPG, DWG, DXF, STEP or ZIP, up to 10 MB.</span>
          </label>
          <div>
            <button
              type="submit"
              disabled={upload.isPending}
              className="btn btn-primary transition-transform duration-150 active:scale-[0.97] disabled:opacity-50 motion-reduce:transition-none"
            >
              {upload.isPending ? 'Uploading…' : 'Upload drawing'}
            </button>
          </div>
        </form>
      )}

      {drawings.isPending && <p role="status" className="mt-4 text-sm text-muted">Loading drawings…</p>}
      {!drawings.isPending && !drawings.error && groups.length === 0 && (
        <p className="mt-4 text-sm text-muted">No drawings attached yet.</p>
      )}

      <div className="mt-5 grid gap-4">
        {groups.map((revisions) => (
          <div key={revisions[0].drawing_key || revisions[0].id} className="rounded-xl border border-line p-4">
            <GroupHeading className="font-semibold text-navy">{revisions[0].name}</GroupHeading>
            <ul className="mt-3 grid gap-2">
              {revisions.map((drawing) => (
                <li
                  key={drawing.id}
                  className="flex flex-wrap items-center justify-between gap-3 rounded-lg bg-cloud px-3 py-2"
                >
                  <div className="text-sm">
                    <span className="font-semibold text-navy">Revision {drawing.revision}</span>
                    <span className="text-muted">
                      {' '}· {drawing.original_filename}
                      {drawing.format ? ` · ${drawing.format.toUpperCase()}` : ''}
                      {drawing.size_bytes ? ` · ${formatSize(drawing.size_bytes)}` : ''}
                      {drawing.created_at ? ` · ${displayDateTime(drawing.created_at)}` : ''}
                    </span>
                    {drawing.note && <p className="mt-0.5 text-muted">{drawing.note}</p>}
                  </div>
                  <button
                    type="button"
                    disabled={downloadingId === drawing.id}
                    onClick={() => download(drawing)}
                    className="btn btn-secondary transition-transform duration-150 active:scale-[0.97] disabled:opacity-50 motion-reduce:transition-none"
                  >
                    {downloadingId === drawing.id ? 'Preparing…' : 'Download'}
                  </button>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
    </section>
  )
}
