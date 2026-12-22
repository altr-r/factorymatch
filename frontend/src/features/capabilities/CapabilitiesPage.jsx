import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router'
import {
  createCapability,
  deleteCapability,
  listCapabilities,
  updateCapability,
} from '../../services/api.js'
import { getMyWorkshop } from '../workshops/api.js'

const emptyForm = {
  process: '',
  material: '',
  machine_type: '',
  min_dimension: '',
  max_dimension: '',
  moq: '',
  lead_time_days: '',
}

function capabilityPayload(form) {
  return {
    ...form,
    moq: Number(form.moq),
    lead_time_days: Number(form.lead_time_days),
  }
}

function CapabilityForm({ initialValue, onSubmit, onCancel, pending }) {
  const [form, setForm] = useState(initialValue || emptyForm)
  const change = (event) => {
    setForm((current) => ({ ...current, [event.target.name]: event.target.value }))
  }

  return (
    <form
      className="grid gap-4 rounded-2xl border border-line bg-white p-5 sm:grid-cols-2"
      onSubmit={(event) => {
        event.preventDefault()
        onSubmit(capabilityPayload(form))
      }}
    >
      <label className="text-sm font-medium text-ink">
        Manufacturing process
        <input className="mt-1.5 w-full rounded-lg border border-line px-3 py-2.5" name="process" value={form.process} onChange={change} maxLength={100} required />
      </label>
      <label className="text-sm font-medium text-ink">
        Supported material
        <input className="mt-1.5 w-full rounded-lg border border-line px-3 py-2.5" name="material" value={form.material} onChange={change} maxLength={100} required />
      </label>
      <label className="text-sm font-medium text-ink sm:col-span-2">
        Machine type
        <input className="mt-1.5 w-full rounded-lg border border-line px-3 py-2.5" name="machine_type" value={form.machine_type} onChange={change} maxLength={100} required />
      </label>
      <label className="text-sm font-medium text-ink">
        Minimum feasible dimensions
        <input className="mt-1.5 w-full rounded-lg border border-line px-3 py-2.5" name="min_dimension" value={form.min_dimension} onChange={change} placeholder="10 x 10 x 5 mm" required />
        <span className="mt-1 block text-xs font-normal text-muted">Length x width x height; supported units are mm, cm, m, and in.</span>
      </label>
      <label className="text-sm font-medium text-ink">
        Maximum feasible dimensions
        <input className="mt-1.5 w-full rounded-lg border border-line px-3 py-2.5" name="max_dimension" value={form.max_dimension} onChange={change} placeholder="500 x 400 x 300 mm" required />
      </label>
      <label className="text-sm font-medium text-ink">
        Minimum order quantity (units)
        <input className="mt-1.5 w-full rounded-lg border border-line px-3 py-2.5" name="moq" type="number" min="1" step="1" value={form.moq} onChange={change} required />
      </label>
      <label className="text-sm font-medium text-ink">
        Estimated lead time (days)
        <input className="mt-1.5 w-full rounded-lg border border-line px-3 py-2.5" name="lead_time_days" type="number" min="1" step="1" value={form.lead_time_days} onChange={change} required />
      </label>
      <div className="flex flex-wrap gap-3 sm:col-span-2">
        <button className="btn btn-primary" type="submit" disabled={pending}>{pending ? 'Saving…' : 'Save capability'}</button>
        {onCancel && <button className="btn btn-secondary" type="button" onClick={onCancel}>Cancel</button>}
      </div>
    </form>
  )
}

function CapabilityCard({ capability, onEdit, onDelete, onConfirmDelete, onCancelDelete, confirming, deleting }) {
  return (
    <article className="rounded-2xl border border-line bg-white p-5">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h2 className="text-lg font-semibold text-navy">{capability.process}</h2>
          <p className="mt-1 text-sm text-muted">{capability.material} · {capability.machine_type}</p>
        </div>
        <div className="flex gap-2">
          <button className="btn btn-secondary" type="button" onClick={onEdit}>Edit</button>
          <button className="btn btn-secondary" type="button" onClick={onDelete} disabled={deleting}>Delete</button>
        </div>
      </div>
      {confirming && (
        <div className="mt-4 flex flex-wrap items-center gap-3 rounded-lg bg-cloud p-3" role="group" aria-label={`Confirm deletion of ${capability.process}`}>
          <p className="mr-auto text-sm text-ink">Delete this capability?</p>
          <button className="btn btn-primary" type="button" onClick={onConfirmDelete} disabled={deleting}>Confirm delete</button>
          <button className="btn btn-secondary" type="button" onClick={onCancelDelete} disabled={deleting}>Cancel</button>
        </div>
      )}
      <dl className="mt-5 grid gap-4 border-t border-line pt-4 sm:grid-cols-2 lg:grid-cols-4">
        <div><dt className="text-xs font-medium text-muted">Feasible dimensions</dt><dd className="mt-1 text-sm text-ink">{capability.min_dimension} – {capability.max_dimension}</dd></div>
        <div><dt className="text-xs font-medium text-muted">Minimum order quantity</dt><dd className="mt-1 text-sm text-ink">{capability.moq} units</dd></div>
        <div><dt className="text-xs font-medium text-muted">Estimated lead time</dt><dd className="mt-1 text-sm text-ink">{capability.lead_time_days} days</dd></div>
      </dl>
    </article>
  )
}

export default function CapabilitiesPage() {
  const queryClient = useQueryClient()
  const [editing, setEditing] = useState(null)
  const [formVisible, setFormVisible] = useState(false)
  const [confirmingDeleteId, setConfirmingDeleteId] = useState(null)
  const [notice, setNotice] = useState('')
  const [mutationError, setMutationError] = useState('')
  const workshopQuery = useQuery({ queryKey: ['manufacturer-workshop'], queryFn: getMyWorkshop })
  const workshopId = workshopQuery.data?.id
  const capabilitiesQuery = useQuery({
    queryKey: ['capabilities', workshopId],
    queryFn: () => listCapabilities(workshopId),
    enabled: Boolean(workshopId),
  })

  const refresh = async () => {
    await queryClient.invalidateQueries({ queryKey: ['capabilities', workshopId] })
    await queryClient.invalidateQueries({ queryKey: ['manufacturer-workshop'] })
  }
  const saveMutation = useMutation({
    mutationFn: (payload) => editing
      ? updateCapability(workshopId, editing.id, payload)
      : createCapability(workshopId, payload),
    onSuccess: async () => {
      await refresh()
      setEditing(null)
      setFormVisible(false)
      setMutationError('')
      setNotice('Capability saved.')
    },
    onError: (error) => {
      setNotice('')
      setMutationError(error.message)
    },
  })
  const deleteMutation = useMutation({
    mutationFn: (capabilityId) => deleteCapability(workshopId, capabilityId),
    onSuccess: async () => {
      await refresh()
      setConfirmingDeleteId(null)
      setMutationError('')
      setNotice('Capability deleted.')
    },
    onError: (error) => {
      setNotice('')
      setMutationError(error.message)
    },
  })

  if (workshopQuery.isPending) return <p role="status">Loading your workshop…</p>
  if (workshopQuery.isError && workshopQuery.error.status === 404) {
    return (
      <section className="mx-auto max-w-3xl rounded-2xl border border-line bg-white p-6">
        <h1 className="text-3xl font-semibold text-navy">Create a workshop first</h1>
        <p className="mt-3 text-muted">Capabilities belong to a workshop. Set up your workshop profile before adding manufacturing capabilities.</p>
        <Link className="btn btn-primary mt-5" to="/my-workshop">Open my workshop</Link>
      </section>
    )
  }
  if (workshopQuery.isError) return <p role="alert">Could not load your workshop: {workshopQuery.error.message}</p>

  return (
    <section aria-labelledby="capabilities-title" className="mx-auto w-full max-w-5xl">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p className="text-sm font-semibold text-muted">{workshopQuery.data.name}</p>
          <h1 id="capabilities-title" className="mt-2 text-3xl font-semibold tracking-tight text-navy sm:text-4xl">Manufacturing capabilities</h1>
          <p className="mt-3 max-w-2xl text-muted">Record the processes, materials, equipment, size limits, minimum quantities, and lead times your workshop supports.</p>
        </div>
        {!formVisible && !editing && <button className="btn btn-primary" type="button" onClick={() => { setNotice(''); setMutationError(''); setFormVisible(true) }}>Add capability</button>}
      </div>

      {notice && <p className="mt-5 rounded-lg bg-emerald-50 p-3 text-sm text-emerald-800" role="status">{notice}</p>}
      {mutationError && <p className="mt-5 rounded-lg bg-rose-50 p-3 text-sm text-rose-800" role="alert">{mutationError}</p>}

      {(formVisible || editing) && (
        <div className="mt-6">
          <h2 className="mb-3 text-lg font-semibold text-navy">{editing ? 'Edit capability' : 'New capability'}</h2>
          <CapabilityForm
            key={editing?.id || 'new'}
            initialValue={editing || emptyForm}
            pending={saveMutation.isPending}
            onCancel={editing ? () => setEditing(null) : () => setFormVisible(false)}
            onSubmit={(payload) => { setNotice(''); setMutationError(''); saveMutation.mutate(payload) }}
          />
        </div>
      )}

      <div className="mt-8 space-y-4">
        {capabilitiesQuery.isPending && <p role="status">Loading capabilities…</p>}
        {capabilitiesQuery.isError && <p role="alert">Could not load capabilities: {capabilitiesQuery.error.message}</p>}
        {capabilitiesQuery.isSuccess && capabilitiesQuery.data.length === 0 && !formVisible && !editing && (
          <div className="rounded-2xl border border-dashed border-line bg-white p-8 text-center">
            <h2 className="font-semibold text-navy">No capabilities recorded yet</h2>
            <p className="mt-2 text-sm text-muted">Add your first process, material, and machine combination to help buyers find your workshop.</p>
          </div>
        )}
        {capabilitiesQuery.data?.map((capability) => (
          <CapabilityCard
            key={capability.id}
            capability={capability}
            deleting={deleteMutation.isPending}
            confirming={confirmingDeleteId === capability.id}
            onEdit={() => { setNotice(''); setMutationError(''); setConfirmingDeleteId(null); setFormVisible(false); setEditing({ ...capability, moq: String(capability.moq), lead_time_days: String(capability.lead_time_days) }) }}
            onDelete={() => setConfirmingDeleteId(capability.id)}
            onConfirmDelete={() => { setNotice(''); setMutationError(''); deleteMutation.mutate(capability.id) }}
            onCancelDelete={() => setConfirmingDeleteId(null)}
          />
        ))}
      </div>
    </section>
  )
}
