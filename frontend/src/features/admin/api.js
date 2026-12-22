// C.2 Administrator Verification and Access Management API calls.
import { request } from "../../services/api.js";

export function listAdminWorkshops({ status = "all", signal } = {}) {
  return request(
    `/api/admin/workshops${status === "all" ? "" : `?status=${status}`}`,
    { signal },
  );
}

export function getAdminWorkshop(workshopId, { signal } = {}) {
  return request(`/api/admin/workshops/${workshopId}`, { signal });
}

export function verifyAdminWorkshop(workshopId, action, note) {
  return request(`/api/admin/workshops/${workshopId}/verify`, {
    method: "POST",
    body: { action, note },
  });
}

export function listAdminUsers(query, { signal } = {}) {
  return request(`/api/admin/users${query.size ? `?${query}` : ""}`, { signal });
}

export function updateAdminUserStatus(id, status) {
  return request(`/api/admin/users/${id}/status`, {
    method: "PATCH",
    body: { status },
  });
}
