import { useMemo, useState } from "react";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, Search, ShieldCheck, UserRoundX } from "lucide-react";
import { RequestError, WorkspaceContent } from "../../components/WorkspaceContent.jsx";
import { useAuth } from "../../context/useAuth.js";
import { listAdminUsers, updateAdminUserStatus } from "./api.js";
import { StatusBadge } from "./AdminShared.jsx";
import { formatDate } from "./adminShared.js";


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
    queryFn: ({ signal }) => listAdminUsers(query, { signal }),
  });
  const updateStatus = useMutation({
    mutationFn: ({ id, nextStatus }) => updateAdminUserStatus(id, nextStatus),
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
