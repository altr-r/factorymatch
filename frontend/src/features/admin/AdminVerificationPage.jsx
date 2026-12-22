import { useMemo, useState } from "react";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Building2, Check, Eye, RotateCcw, Search, X } from "lucide-react";
import { RequestError, WorkspaceContent } from "../../components/WorkspaceContent.jsx";
import { useAuth } from "../../context/useAuth.js";
import { getAdminWorkshop, listAdminWorkshops, verifyAdminWorkshop } from "./api.js";
import { StatusBadge } from "./AdminShared.jsx";
import { formatDate, label, workshopStatuses } from "./adminShared.js";
import { AuthenticatedWorkshopPhoto } from "../workshops/AuthenticatedWorkshopPhoto.jsx";

function WorkshopDetail({ workshopId, onClose }) {
  const { user } = useAuth();
  const client = useQueryClient();
  const [note, setNote] = useState("");
  const [notice, setNotice] = useState("");
  const detail = useQuery({
    queryKey: ["admin-workshop", user.id, workshopId],
    queryFn: ({ signal }) => getAdminWorkshop(workshopId, { signal }),
  });
  const review = useMutation({
    mutationFn: (action) => verifyAdminWorkshop(workshopId, action, note.trim()),
    onSuccess: async (updated) => {
      setNotice(`Workshop marked ${label(updated.verification_status)}.`);
      setNote("");
      await Promise.all([
        client.invalidateQueries({ queryKey: ["admin-workshops", user.id] }),
        client.invalidateQueries({
          queryKey: ["admin-workshop", user.id, workshopId],
        }),
      ]);
    },
  });
  const workshop = detail.data;
  const needsNote = (action) =>
    ["reject", "request-correction"].includes(action) && !note.trim();

  return (
    <section
      aria-label="Workshop review detail"
      className="rounded-2xl border border-line bg-white"
    >
      <div className="flex items-start justify-between gap-4 border-b border-line p-6">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.14em] text-muted">
            Workshop review
          </p>
          <h2 className="mt-2 text-2xl font-semibold text-navy">
            {workshop?.name || "Loading workshop"}
          </h2>
          {workshop && (
            <div className="mt-3">
              <StatusBadge status={workshop.verification_status} />
            </div>
          )}
        </div>
        <button
          type="button"
          onClick={onClose}
          className="btn btn-secondary px-3"
          aria-label="Close workshop detail"
        >
          <X size={18} />
        </button>
      </div>
      <div className="space-y-6 p-6">
        {detail.isPending && (
          <p role="status" className="text-muted">
            Loading registration details…
          </p>
        )}
        <RequestError error={detail.error || review.error} />
        {notice && (
          <p
            role="status"
            className="rounded-lg bg-green-50 p-3 text-sm font-medium text-green-800"
          >
            {notice}
          </p>
        )}
        {workshop && (
          <>
            <dl className="grid gap-x-8 gap-y-4 text-sm sm:grid-cols-2">
              {[
                ["Owner", workshop.owner_name],
                ["Owner email", workshop.owner_email],
                ["Address", workshop.address],
                ["Operating areas", workshop.operating_locations],
                ["Contact", workshop.contact_details],
                ["Submitted", formatDate(workshop.created_at)],
                ["Last updated", formatDate(workshop.updated_at)],
                [
                  "Verified",
                  workshop.verified_at
                    ? formatDate(workshop.verified_at)
                    : "Not approved",
                ],
              ].map(([term, value]) => (
                <div key={term} className="border-b border-line/70 pb-3">
                  <dt className="font-semibold text-navy">{term}</dt>
                  <dd className="mt-1 break-words text-muted">
                    {value || "Not provided"}
                  </dd>
                </div>
              ))}
            </dl>
            <div>
              <h3 className="font-semibold text-navy">Description</h3>
              <p className="mt-2 whitespace-pre-wrap text-sm leading-6 text-muted">
                {workshop.description || "No description provided."}
              </p>
            </div>
            {workshop.verification_note && (
              <div className="rounded-xl bg-cloud p-4 text-sm">
                <h3 className="font-semibold text-navy">
                  Recorded review note
                </h3>
                <p className="mt-1 whitespace-pre-wrap text-muted">
                  {workshop.verification_note}
                </p>
              </div>
            )}
            <div>
              <h3 className="font-semibold text-navy">Previous-work photos</h3>
              {workshop.photos?.length ? (
                <div className="mt-3 grid gap-3 sm:grid-cols-2">
                  {workshop.photos.map((photo) => (
                    <figure
                      key={photo.id}
                      className="overflow-hidden rounded-xl border border-line bg-cloud"
                    >
                      <AuthenticatedWorkshopPhoto
                        workshopId={workshop.id}
                        photo={photo}
                        alt={photo.caption || `${workshop.name} previous work`}
                      />
                      {photo.caption && (
                        <figcaption className="p-3 text-sm text-muted">
                          {photo.caption}
                        </figcaption>
                      )}
                    </figure>
                  ))}
                </div>
              ) : (
                <p className="mt-2 text-sm text-muted">No photos uploaded.</p>
              )}
            </div>
            <div>
              <label
                htmlFor="review-note"
                className="text-sm font-semibold text-navy"
              >
                Review note
              </label>
              <textarea
                id="review-note"
                value={note}
                onChange={(event) => setNote(event.target.value)}
                rows={4}
                maxLength={2000}
                placeholder="Required when rejecting or requesting correction. Optional when approving."
                className="mt-2 w-full rounded-xl border border-line bg-white px-3 py-2 text-sm outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:ring-2 focus:ring-brand/20"
              />
            </div>
            <div className="flex flex-wrap gap-2 border-t border-line pt-5">
              <button
                type="button"
                disabled={
                  review.isPending ||
                  workshop.verification_status === "approved"
                }
                onClick={() => review.mutate("approve")}
                className="btn btn-primary"
              >
                <Check size={17} /> Approve workshop
              </button>
              <button
                type="button"
                disabled={
                  review.isPending ||
                  workshop.verification_status === "approved"
                }
                onClick={() => review.mutate("start-review")}
                className="btn btn-secondary"
              >
                <Eye size={17} /> Start review
              </button>
              <button
                type="button"
                disabled={review.isPending || needsNote("request-correction")}
                onClick={() => review.mutate("request-correction")}
                className="btn btn-secondary"
              >
                <RotateCcw size={17} /> Request correction
              </button>
              <button
                type="button"
                disabled={review.isPending || needsNote("reject")}
                onClick={() => review.mutate("reject")}
                className="btn border border-red-200 bg-white text-red-700 hover:bg-red-50"
              >
                <X size={17} /> Reject workshop
              </button>
            </div>
          </>
        )}
      </div>
    </section>
  );
}

export function AdminVerificationPage() {
  const { user } = useAuth();
  const [status, setStatus] = useState("all");
  const [search, setSearch] = useState("");
  const [selectedId, setSelectedId] = useState(null);
  const workshops = useQuery({
    queryKey: ["admin-workshops", user.id, status],
    queryFn: ({ signal }) => listAdminWorkshops({ status, signal }),
  });
  const visible = useMemo(() => {
    const term = search.trim().toLowerCase();
    if (!term) return workshops.data || [];
    return (workshops.data || []).filter((workshop) =>
      [
        workshop.name,
        workshop.address,
        workshop.owner_name,
        workshop.owner_email,
      ].some((value) => value?.toLowerCase().includes(term)),
    );
  }, [search, workshops.data]);

  return (
    <WorkspaceContent
      title="Verification queue"
      description="Review registration details and photos, then approve, reject, or request a correction with a recorded reason."
    >
      <div className="flex flex-wrap items-end gap-3 rounded-2xl border border-line bg-white p-4">
        <label className="min-w-52 flex-1 text-sm font-semibold text-navy">
          Search workshops
          <span className="relative mt-2 block">
            <Search
              className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted"
              size={17}
            />
            <input
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Name, owner, email, or address"
              className="h-11 w-full rounded-lg border border-line pl-10 pr-3 font-normal outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:ring-2 focus:ring-brand/20"
            />
          </span>
        </label>
        <label className="text-sm font-semibold text-navy">
          Status
          <select
            value={status}
            onChange={(event) => setStatus(event.target.value)}
            className="mt-2 block h-11 rounded-lg border border-line bg-white px-3 font-normal"
          >
            {workshopStatuses.map(([value, text]) => (
              <option key={value} value={value}>
                {text}
              </option>
            ))}
          </select>
        </label>
      </div>
      <RequestError error={workshops.error} />
      <div
        className={`grid items-start gap-5 ${selectedId ? "xl:grid-cols-[minmax(0,1fr)_minmax(420px,0.9fr)]" : ""}`}
      >
        <section
          aria-label="Workshops"
          className="overflow-hidden rounded-2xl border border-line bg-white"
        >
          {workshops.isPending && (
            <p role="status" className="p-6 text-muted">
              Loading workshops…
            </p>
          )}
          {workshops.isSuccess && visible.length === 0 && (
            <p className="p-6 text-muted">No workshops match this view.</p>
          )}
          <ul className="divide-y divide-line">
            {visible.map((workshop) => (
              <li key={workshop.id}>
                <button
                  type="button"
                  onClick={() => setSelectedId(workshop.id)}
                  aria-pressed={selectedId === workshop.id}
                  className={`grid w-full gap-3 p-5 text-left transition-colors duration-150 hover:bg-cloud sm:grid-cols-[1fr_auto] ${selectedId === workshop.id ? "bg-blue-50/70" : ""}`}
                >
                  <span>
                    <span className="flex items-center gap-2 font-semibold text-navy">
                      <Building2 size={17} className="text-brand" />
                      {workshop.name}
                    </span>
                    <span className="mt-1 block text-sm text-muted">
                      {workshop.owner_name} · {workshop.owner_email}
                    </span>
                    <span className="mt-1 block text-sm text-muted">
                      {workshop.address}
                    </span>
                  </span>
                  <span className="flex items-start gap-3 sm:flex-col sm:items-end">
                    <StatusBadge status={workshop.verification_status} />
                    <span className="text-xs text-muted">
                      Submitted {formatDate(workshop.created_at)}
                    </span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </section>
        {selectedId && (
          <WorkshopDetail
            key={selectedId}
            workshopId={selectedId}
            onClose={() => setSelectedId(null)}
          />
        )}
      </div>
    </WorkspaceContent>
  );
}

