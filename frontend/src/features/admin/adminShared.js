export const workshopStatuses = [
  ["all", "All workshops"],
  ["pending", "Pending"],
  ["under-review", "Under review"],
  ["correction-requested", "Correction requested"],
  ["approved", "Approved"],
  ["rejected", "Rejected"],
];

export const statusStyles = {
  pending: "bg-amber-50 text-amber-800 ring-amber-200",
  "under-review": "bg-blue-50 text-blue-800 ring-blue-200",
  "correction-requested": "bg-orange-50 text-orange-800 ring-orange-200",
  approved: "bg-green-50 text-green-800 ring-green-200",
  rejected: "bg-red-50 text-red-800 ring-red-200",
  active: "bg-green-50 text-green-800 ring-green-200",
  suspended: "bg-red-50 text-red-800 ring-red-200",
};

export function label(value) {
  return String(value || "unknown").replaceAll("-", " ");
}

export function formatDate(value) {
  if (!value) return "Not recorded";
  return new Intl.DateTimeFormat("en-GB", { dateStyle: "medium" }).format(
    new Date(value),
  );
}

