import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Link } from 'react-router'
import {
  Sparkles,
  Wallet,
  Factory,
  ClipboardList,
  ArrowRight,
  LoaderCircle,
} from 'lucide-react'

import {
  WorkspaceContent,
  RequestError,
} from '../../components/WorkspaceContent.jsx'

import { generateAIPlan } from './api.js'

const currency = new Intl.NumberFormat('en-BD', {
  style: 'currency',
  currency: 'BDT',
  maximumFractionDigits: 0,
})

const inputClass =
  'mt-1 w-full rounded-lg border border-line bg-white px-3 py-2.5 text-sm text-navy'

const initialForm = {
  budget_bdt: '50000',
  requirements: '',
  quantity: '',
  process: '',
  material: '',
  district: '',
  consent: false,
}

function SectionTitle({ icon, children }) {
  const Icon = icon

  return (
    <h2 className="flex items-center gap-2 text-lg font-semibold text-navy">
      <Icon className="h-5 w-5 text-brand" />
      {children}
    </h2>
  )
}

export default function AIAssistantPage() {
  const [form, setForm] = useState(initialForm)

  const mutation = useMutation({
    mutationFn: generateAIPlan,
    retry: false,
    gcTime: 0,
  })

  const plan = mutation.data

  function updateField(name, value) {
    setForm((previous) => ({
      ...previous,
      [name]: value,
    }))
  }

  function handleSubmit(event) {
    event.preventDefault()

    if (!form.consent || mutation.isPending) return

    mutation.mutate({
      ...form,
      budget_bdt: Number(form.budget_bdt),
      quantity: Number(form.quantity || 0),
      requirements: form.requirements.trim(),
      process: form.process.trim(),
      material: form.material.trim(),
      district: form.district.trim(),
    })
  }

  return (
    <WorkspaceContent
      title="AI Assistant"
      description="Plan your manufacturing budget, find suitable workshops and prepare your first request for quotation."
    >
      {/* Manufacturing requirements form */}
      <section className="rounded-xl border border-line bg-white p-6">

        <div className="mb-5 flex items-center gap-3">
          <div className="rounded-xl bg-blue-50 p-3 text-brand">
            <Sparkles className="h-6 w-6" />
          </div>

          <div>
            <h2 className="text-xl font-semibold text-navy">
              Your manufacturing plan
            </h2>

            <p className="text-sm text-muted">
              Powered by Google Gemini
            </p>
          </div>
        </div>

        <form onSubmit={handleSubmit}>

          <fieldset
            disabled={mutation.isPending}
            className="space-y-5"
          >
            <label className="block text-sm font-medium text-navy">
              Available budget (BDT)

              <input
                type="number"
                min="1"
                max="100000000"
                step="1"
                required
                className={inputClass}
                value={form.budget_bdt}
                onChange={(e) =>
                  updateField('budget_bdt', e.target.value)
                }
              />
            </label>

            <label className="block text-sm font-medium text-navy">
              What would you like to manufacture?

              <textarea
                rows={4}
                required
                maxLength={1500}
                className={inputClass}
                placeholder="Example: I want to manufacture 50 aluminium components for a small business."
                value={form.requirements}
                onChange={(e) =>
                  updateField('requirements', e.target.value)
                }
              />
            </label>

            <div className="grid gap-4 sm:grid-cols-2">

              <label className="block text-sm font-medium text-navy">
                Quantity (optional)

                <input
                  type="number"
                  min="1"
                  max="1000000"
                  step="1"
                  className={inputClass}
                  placeholder="50"
                  value={form.quantity}
                  onChange={(e) =>
                    updateField('quantity', e.target.value)
                  }
                />
              </label>

              <label className="block text-sm font-medium text-navy">
                Preferred district (optional)

                <input
                  type="text"
                  maxLength={100}
                  className={inputClass}
                  placeholder="Dhaka"
                  value={form.district}
                  onChange={(e) =>
                    updateField('district', e.target.value)
                  }
                />
              </label>

              <label className="block text-sm font-medium text-navy">
                Manufacturing process (optional)

                <input
                  type="text"
                  maxLength={100}
                  className={inputClass}
                  placeholder="CNC machining"
                  value={form.process}
                  onChange={(e) =>
                    updateField('process', e.target.value)
                  }
                />
              </label>

              <label className="block text-sm font-medium text-navy">
                Preferred material (optional)

                <input
                  type="text"
                  maxLength={100}
                  className={inputClass}
                  placeholder="Aluminium"
                  value={form.material}
                  onChange={(e) =>
                    updateField('material', e.target.value)
                  }
                />
              </label>

            </div>

            <label className="flex items-start gap-3 rounded-lg bg-cloud p-4 text-sm text-muted">

              <input
                type="checkbox"
                className="mt-1"
                required
                checked={form.consent}
                onChange={(e) =>
                  updateField('consent', e.target.checked)
                }
              />

              <span>
                I agree to send these manufacturing requirements
                and public workshop data to Google Gemini.
                Do not include confidential designs or personal
                information.
              </span>

            </label>

            <button
              type="submit"
              disabled={
                mutation.isPending ||
                !form.consent ||
                !form.requirements.trim()
              }
              className="inline-flex items-center gap-2 rounded-lg bg-brand px-5 py-3 font-medium text-white disabled:opacity-50"
            >
              {mutation.isPending ? (
                <>
                  <LoaderCircle className="h-5 w-5 animate-spin" />
                  Generating your plan...
                </>
              ) : (
                <>
                  <Sparkles className="h-5 w-5" />
                  Generate manufacturing plan
                </>
              )}
            </button>

          </fieldset>

        </form>

        {mutation.isPending && (
          <p role="status" className="mt-4 text-sm text-muted">
            Analysing your budget and available workshops.
            This may take several seconds.
          </p>
        )}

        <div className="mt-4">
          <RequestError error={mutation.error} />
        </div>

      </section>

      {/* AI-generated results */}
      {plan && (
        <div className="space-y-6" aria-live="polite">

          {/* AI recommendation summary */}
          <section className="rounded-xl border border-line bg-white p-6">

            <SectionTitle icon={Sparkles}>
              Your AI recommendation
            </SectionTitle>

            <p className="mt-4 whitespace-pre-wrap text-sm leading-7 text-navy">
              {plan.summary}
            </p>

            <div className="mt-5 grid gap-4 sm:grid-cols-2">

              <div className="rounded-lg bg-cloud p-4">
                <p className="text-sm text-muted">
                  Suggested process
                </p>

                <p className="mt-1 font-semibold text-navy">
                  {plan.suggested_process}
                </p>
              </div>

              <div className="rounded-lg bg-cloud p-4">
                <p className="text-sm text-muted">
                  Suggested material
                </p>

                <p className="mt-1 font-semibold text-navy">
                  {plan.suggested_material}
                </p>
              </div>

            </div>

          </section>

          {/* Budget breakdown */}
          <section className="rounded-xl border border-line bg-white p-6">

            <SectionTitle icon={Wallet}>
              Suggested budget allocation
            </SectionTitle>

            <p className="mt-3 text-sm text-muted">
              Total available budget
            </p>

            <p className="mt-1 text-3xl font-semibold text-navy">
              {currency.format(plan.budget_bdt)}
            </p>

            <div className="mt-6 space-y-5">

              {plan.budget_plan.map((item) => (
                <div key={item.category}>

                  <div className="mb-2 flex flex-wrap items-center justify-between gap-2 text-sm">

                    <span className="font-medium text-navy">
                      {item.category}
                    </span>

                    <span className="text-muted">
                      {currency.format(item.amount_bdt)}
                      {' · '}
                      {item.percentage}%
                    </span>

                  </div>

                  <div className="h-2.5 overflow-hidden rounded-full bg-cloud">

                    <div
                      className="h-full rounded-full bg-brand"
                      style={{
                        width: `${item.percentage}%`,
                      }}
                    />

                  </div>

                </div>
              ))}

            </div>

            <p className="mt-5 rounded-lg bg-amber-50 p-3 text-sm text-amber-800">
              {plan.note}
            </p>

          </section>

          {/* Recommended workshops */}
          <section className="rounded-xl border border-line bg-white p-6">

            <SectionTitle icon={Factory}>
              Recommended workshops
            </SectionTitle>

            <p className="mt-2 text-sm text-muted">
              Recommendations based on approved workshop
              capabilities recorded in FactoryMatch.
            </p>

            {plan.recommended_workshops.length === 0 ? (

              <div className="mt-4 rounded-lg bg-cloud p-4 text-sm text-muted">
                No suitable workshop recommendations were returned.
                Try broader search filters or explore the workshop
                catalogue directly.
              </div>

            ) : (

              <div className="mt-5 grid gap-4 lg:grid-cols-3">

                {plan.recommended_workshops.map((workshop) => (
                  <article
                    key={workshop.workshop_id}
                    className="rounded-xl border border-line p-4"
                  >

                    <h3 className="font-semibold text-navy">
                      {workshop.name}
                    </h3>

                    <p className="mt-1 text-sm text-muted">
                      {workshop.district ||
                        workshop.operating_locations ||
                        'Location not specified'}
                    </p>

                    <span className="mt-3 inline-block rounded-full bg-emerald-50 px-3 py-1 text-xs font-medium text-emerald-700">
                      Verified workshop
                    </span>

                    <dl className="mt-4 space-y-3 text-sm">

                      <div>
                        <dt className="text-muted">
                          Process
                        </dt>

                        <dd className="font-medium text-navy">
                          {workshop.process}
                        </dd>
                      </div>

                      <div>
                        <dt className="text-muted">
                          Material
                        </dt>

                        <dd className="font-medium text-navy">
                          {workshop.material}
                        </dd>
                      </div>

                      <div>
                        <dt className="text-muted">
                          Minimum order quantity
                        </dt>

                        <dd className="font-medium text-navy">
                          {workshop.moq || 'Not specified'}
                        </dd>
                      </div>

                    </dl>

                    <Link
                      to={`/workshops/${workshop.workshop_id}`}
                      className="mt-4 inline-flex items-center gap-2 text-sm font-semibold text-brand"
                    >
                      View workshop
                      <ArrowRight className="h-4 w-4" />
                    </Link>

                  </article>
                ))}

              </div>

            )}

            <Link
              to="/search"
              className="mt-5 inline-flex items-center gap-2 text-sm font-semibold text-brand"
            >
              Browse all workshops
              <ArrowRight className="h-4 w-4" />
            </Link>

          </section>

          {/* RFQ preparation guidance */}
          <section className="rounded-xl border border-line bg-white p-6">

            <SectionTitle icon={ClipboardList}>
              RFQ preparation checklist
            </SectionTitle>

            <ul className="mt-4 list-disc space-y-3 pl-5 text-sm leading-6 text-navy">

              {plan.rfq_checklist.map((item, index) => (
                <li key={index}>{item}</li>
              ))}

            </ul>

          </section>

          {/* Next steps */}
          <section className="rounded-xl border border-line bg-white p-6">

            <SectionTitle icon={ArrowRight}>
              Your next steps
            </SectionTitle>

            <ol className="mt-4 list-decimal space-y-3 pl-5 text-sm leading-6 text-navy">

              {plan.next_steps.map((step, index) => (
                <li key={index}>{step}</li>
              ))}

            </ol>

            <Link
              to="/rfqs/new"
              className="mt-6 inline-flex items-center gap-2 rounded-lg bg-brand px-5 py-3 text-sm font-semibold text-white"
            >
              Create RFQ
              <ArrowRight className="h-4 w-4" />
            </Link>

          </section>

        </div>
      )}

    </WorkspaceContent>
  )
}
