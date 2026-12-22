import { label, statusStyles } from "./adminShared.js";

export function StatusBadge({ status }) {
  return (
    <span
      className={`inline-flex items-center rounded-full px-2.5 py-1 text-xs font-semibold capitalize ring-1 ring-inset ${statusStyles[status] || "bg-slate-50 text-slate-700 ring-slate-200"}`}
    >
      {label(status)}
    </span>
  );
}

