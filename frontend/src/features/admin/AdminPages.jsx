import { useMemo, useState } from "react";
import { Link } from "react-router";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Building2,
  Check,
  ClipboardCheck,
  Eye,
  RotateCcw,
  Search,
  ShieldCheck,
  UserRoundX,
  Users,
  X,
} from "lucide-react";
import {
  RequestError,
  WorkspaceContent,
} from "../../components/WorkspaceContent.jsx";
import { useAuth } from "../../context/useAuth.js";
import { API_BASE_URL, request } from "../../services/api.js";

const workshopStatuses = [
  ["all", "All workshops"],
  ["pending", "Pending"],
  ["under-review", "Under review"],
  ["correction-requested", "Correction requested"],
  ["approved", "Approved"],
  ["rejected", "Rejected"],
];

const statusStyles = {
  pending: "bg-amber-50 text-amber-800 ring-amber-200",
  "under-review": "bg-blue-50 text-blue-800 ring-blue-200",
  "correction-requested": "bg-orange-50 text-orange-800 ring-orange-200",
  approved: "bg-green-50 text-green-800 ring-green-200",
  rejected: "bg-red-50 text-red-800 ring-red-200",
  active: "bg-green-50 text-green-800 ring-green-200",
  suspended: "bg-red-50 text-red-800 ring-red-200",
};

function label(value) {
  return String(value || "unknown").replaceAll("-", " ");
}

function StatusBadge({ status }) {
  return (
    <span
      className={`inline-flex items-center rounded-full px-2.5 py-1 text-xs font-semibold capitalize ring-1 ring-inset ${statusStyles[status] || "bg-slate-50 text-slate-700 ring-slate-200"}`}
    >
      {label(status)}
    </span>
  );
}

function formatDate(value) {
  if (!value) return "Not recorded";
  return new Intl.DateTimeFormat("en-GB", { dateStyle: "medium" }).format(
    new Date(value),
  );
}

function photoSrc(photo) {
  if (!photo?.url) return "";
  return photo.url.startsWith("http")
    ? photo.url
    : `${API_BASE_URL}${photo.url}`;
}

export function AdminDashboardPage() {
  const { user } = useAuth();
  const workshops = useQuery({
    queryKey: ["admin-workshops", user.id, "all"],
    queryFn: ({ signal }) => request("/api/admin/workshops", { signal }),
  });
  const users = useQuery({
    queryKey: ["admin-users", user.id, "all", "all"],
    queryFn: ({ signal }) => request("/api/admin/users", { signal }),
  });
  const pending =
    workshops.data?.filter((workshop) =>
      ["pending", "under-review"].includes(workshop.verification_status),
    ).length || 0;
  const corrections =
    workshops.data?.filter(
      (workshop) => workshop.verification_status === "correction-requested",
    ).length || 0;
  const suspended =
    users.data?.filter((account) => account.status === "suspended").length || 0;

  return (
    <WorkspaceContent
      title="Admin dashboard"
      description="Review workshop registrations and control account access from one register."
    >
      <RequestError error={workshops.error || users.error} />
      <div className="grid gap-4 lg:grid-cols-3">
        <Link
          to="/admin/verification"
          className="linked-card rounded-2xl border border-line bg-white p-6"
        >
          <ClipboardCheck className="text-brand" aria-hidden="true" />
          <p className="mt-5 text-4xl font-semibold tracking-tight text-navy">
            {workshops.isPending ? "—" : pending}
          </p>
          <h2 className="mt-2 font-semibold text-navy">
            Workshops awaiting review
          </h2>
          <p className="mt-1 text-sm text-muted">
            {corrections} correction request{corrections === 1 ? "" : "s"}{" "}
            outstanding.
          </p>
        </Link>
        <Link
          to="/admin/users"
          className="linked-card rounded-2xl border border-line bg-white p-6"
        >
          <Users className="text-brand" aria-hidden="true" />
          <p className="mt-5 text-4xl font-semibold tracking-tight text-navy">
            {users.isPending ? "—" : users.data?.length || 0}
          </p>
          <h2 className="mt-2 font-semibold text-navy">Registered accounts</h2>
          <p className="mt-1 text-sm text-muted">
            {suspended} suspended account{suspended === 1 ? "" : "s"}.
          </p>
        </Link>
        <div className="rounded-2xl bg-navy p-6 text-white">
          <ShieldCheck aria-hidden="true" />
          <h2 className="mt-5 text-xl font-semibold">
            Approval controls discovery
          </h2>
          <p className="mt-2 text-sm leading-6 text-blue-100">
            Only approved workshops are shown as verified and become eligible
            for RFQ invitations.
          </p>
        </div>
      </div>
    </WorkspaceContent>
  );
}

function WorkshopDetail({ workshopId, onClose }) {
  const { user } = useAuth();
  const client = useQueryClient();
  const [note, setNote] = useState("");
  const [notice, setNotice] = useState("");
  const detail = useQuery({
    queryKey: ["admin-workshop", user.id, workshopId],
    queryFn: ({ signal }) =>
      request(`/api/admin/workshops/${workshopId}`, { signal }),
  });
  const review = useMutation({
    mutationFn: (action) =>
      request(`/api/admin/workshops/${workshopId}/verify`, {
        method: "POST",
        body: { action, note: note.trim() },
      }),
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
                      <img
                        src={photoSrc(photo)}
                        alt={photo.caption || `${workshop.name} previous work`}
                        className="aspect-[4/3] w-full object-cover"
                        loading="lazy"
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
    queryFn: ({ signal }) =>
      request(
        `/api/admin/workshops${status === "all" ? "" : `?status=${status}`}`,
        { signal },
      ),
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

export function AdminUsersPage() {
  const { user } = useAuth();
  const client = useQueryClient();
  const [role, setRole] = useState("all");
  const [status, setStatus] = useState("all");
  const [search, setSearch] = useState("");
  const [confirmingId, setConfirmingId] = useState(null);
  const query = new URLSearchParams();
  if (role !== "all") query.set("role", role);
  if (status !== "all") query.set("status", status);
  const users = useQuery({
    queryKey: ["admin-users", user.id, role, status],
    queryFn: ({ signal }) =>
      request(`/api/admin/users${query.size ? `?${query}` : ""}`, { signal }),
  });
  const updateStatus = useMutation({
    mutationFn: ({ id, nextStatus }) =>
      request(`/api/admin/users/${id}/status`, {
        method: "PATCH",
        body: { status: nextStatus },
      }),
    onSuccess: async () => {
      setConfirmingId(null);
      await client.invalidateQueries({ queryKey: ["admin-users", user.id] });
    },
  });
  const visible = useMemo(() => {
    const term = search.trim().toLowerCase();
    if (!term) return users.data || [];
    return (users.data || []).filter((account) =>
      [account.name, account.email, account.role, account.status].some(
        (value) => value?.toLowerCase().includes(term),
      ),
    );
  }, [search, users.data]);

  return (
    <WorkspaceContent
      title="User access"
      description="Filter registered accounts and suspend or reactivate access. Administrator accounts cannot be suspended."
    >
      <div className="flex flex-wrap items-end gap-3 rounded-2xl border border-line bg-white p-4">
        <label className="min-w-52 flex-1 text-sm font-semibold text-navy">
          Search accounts
          <span className="relative mt-2 block">
            <Search
              className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted"
              size={17}
            />
            <input
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Name or email"
              className="h-11 w-full rounded-lg border border-line pl-10 pr-3 font-normal outline-none transition-[border-color,box-shadow] duration-150 focus:border-brand focus:ring-2 focus:ring-brand/20"
            />
          </span>
        </label>
        <label className="text-sm font-semibold text-navy">
          Role
          <select
            value={role}
            onChange={(event) => setRole(event.target.value)}
            className="mt-2 block h-11 rounded-lg border border-line bg-white px-3 font-normal"
          >
            <option value="all">All roles</option>
            <option value="buyer">Buyers</option>
            <option value="manufacturer">Manufacturers</option>
            <option value="admin">Admins</option>
          </select>
        </label>
        <label className="text-sm font-semibold text-navy">
          Status
          <select
            value={status}
            onChange={(event) => setStatus(event.target.value)}
            className="mt-2 block h-11 rounded-lg border border-line bg-white px-3 font-normal"
          >
            <option value="all">All statuses</option>
            <option value="active">Active</option>
            <option value="pending">Pending</option>
            <option value="suspended">Suspended</option>
          </select>
        </label>
      </div>
      <RequestError error={users.error || updateStatus.error} />
      <section
        aria-label="Accounts"
        className="overflow-hidden rounded-2xl border border-line bg-white"
      >
        {users.isPending && (
          <p role="status" className="p-6 text-muted">
            Loading accounts…
          </p>
        )}
        {users.isSuccess && visible.length === 0 && (
          <p className="p-6 text-muted">No accounts match this view.</p>
        )}
        <ul className="divide-y divide-line">
          {visible.map((account) => {
            const suspended = account.status === "suspended";
            const confirming = confirmingId === account.id;
            return (
              <li
                key={account.id}
                className="grid gap-4 p-5 md:grid-cols-[1fr_auto] md:items-center"
              >
                <div>
                  <div className="flex flex-wrap items-center gap-2">
                    <h2 className="font-semibold text-navy">{account.name}</h2>
                    <StatusBadge status={account.status} />
                    <span className="rounded-full bg-cloud px-2.5 py-1 text-xs font-semibold capitalize text-muted">
                      {account.role}
                    </span>
                  </div>
                  <p className="mt-1 text-sm text-muted">
                    {account.email} · Registered{" "}
                    {formatDate(account.created_at)}
                  </p>
                </div>
                {account.role === "admin" ? (
                  <span className="inline-flex items-center gap-2 text-sm font-medium text-muted">
                    <ShieldCheck size={17} /> Protected admin
                  </span>
                ) : confirming ? (
                  <div
                    className="flex flex-wrap items-center gap-2"
                    role="group"
                    aria-label={`Confirm ${suspended ? "reactivation" : "suspension"} for ${account.name}`}
                  >
                    <span className="text-sm font-medium text-navy">
                      {suspended
                        ? "Reactivate this account?"
                        : "Suspend this account?"}
                    </span>
                    <button
                      type="button"
                      disabled={updateStatus.isPending}
                      className={
                        suspended
                          ? "btn btn-primary"
                          : "btn bg-red-700 text-white hover:bg-red-800"
                      }
                      onClick={() =>
                        updateStatus.mutate({
                          id: account.id,
                          nextStatus: suspended ? "active" : "suspended",
                        })
                      }
                    >
                      {updateStatus.isPending
                        ? "Updating…"
                        : suspended
                          ? "Reactivate"
                          : "Suspend"}
                    </button>
                    <button
                      type="button"
                      disabled={updateStatus.isPending}
                      className="btn btn-secondary"
                      onClick={() => setConfirmingId(null)}
                    >
                      Cancel
                    </button>
                  </div>
                ) : (
                  <button
                    type="button"
                    className="btn btn-secondary"
                    onClick={() => setConfirmingId(account.id)}
                  >
                    {suspended ? <Check size={17} /> : <UserRoundX size={17} />}
                    {suspended ? "Reactivate account" : "Suspend account"}
                  </button>
                )}
              </li>
            );
          })}
        </ul>
      </section>
    </WorkspaceContent>
  );
}
