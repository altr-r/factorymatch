export const API_BASE_URL = (import.meta.env.VITE_API_URL || "http://localhost:8080").replace(/\/$/, "");

export async function request(path, { method = "GET", body, auth = true, accessToken, baseUrl = API_BASE_URL, signal } = {}) {
  const headers = {};
  const token = auth ? accessToken ?? localStorage.getItem("token") : null;
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";

  let response;
  try {
    response = await fetch(`${baseUrl.replace(/\/$/, "")}${path}`, {
      method,
      signal,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch (error) {
    if (error.name === "AbortError") throw error;
    throw new Error(
      "Could not reach the FactoryMatch server. Check that the backend is running and try again.",
      { cause: error },
    );
  }
  if (response.status === 204) return null;

  const text = await response.text();
  let payload = null;
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = null;
    }
  }
  if (!response.ok) {
    const error = new Error(
      payload?.error || `Request failed (${response.status})`,
    );
    error.status = response.status;
    throw error;
  }
  return payload;
}


export function listCapabilities(workshopId) {
  return request(`/api/workshops/${workshopId}/capabilities`);
}

export function createCapability(workshopId, capability) {
  return request(`/api/workshops/${workshopId}/capabilities`, {
    method: "POST",
    body: capability,
  });
}

export function updateCapability(workshopId, capabilityId, capability) {
  return request(`/api/workshops/${workshopId}/capabilities/${capabilityId}`, {
    method: "PUT",
    body: capability,
  });
}

export function deleteCapability(workshopId, capabilityId) {
  return request(`/api/workshops/${workshopId}/capabilities/${capabilityId}`, {
    method: "DELETE",
  });
}






export function getRFQMatches(rfqId, district = "") {
  const query = district ? `?district=${encodeURIComponent(district)}` : "";
  return request(`/api/buyer/rfqs/${rfqId}/matches${query}`);
}

export function getBuyerRFQInvitations(rfqId) {
  return request(`/api/buyer/rfqs/${rfqId}/invitations`);
}

export function createRFQInvitations(rfqId, workshopIds, district = "", shortlistedWorkshopIds = []) {
  return request(`/api/buyer/rfqs/${rfqId}/invitations`, {
    method: "POST",
    body: { workshop_ids: workshopIds, shortlisted_workshop_ids: shortlistedWorkshopIds, district },
  });
}

export function listManufacturerInvitations() {
  return request("/api/manufacturer/invitations");
}

export function respondToRFQInvitation(invitationId, status) {
  return request(`/api/manufacturer/invitations/${invitationId}`, {
    method: "PATCH",
    body: { status },
  });
}

export function getBuyerRFQClarifications(rfqId) {
  return request(`/api/buyer/rfqs/${rfqId}/clarifications`);
}

export function createBuyerRFQClarification(rfqId, invitationId, message) {
  return request(
    `/api/buyer/rfqs/${rfqId}/invitations/${invitationId}/clarifications`,
    {
      method: "POST",
      body: { message },
    },
  );
}

export function getManufacturerClarificationThread(invitationId) {
  return request(
    `/api/manufacturer/invitations/${invitationId}/clarifications`,
  );
}

export function createManufacturerClarification(invitationId, message) {
  return request(
    `/api/manufacturer/invitations/${invitationId}/clarifications`,
    {
      method: "POST",
      body: { message },
    },
  );
}

export async function requestForm(path, formData, { accessToken, baseUrl = API_BASE_URL, signal } = {}) {
  const token = accessToken ?? localStorage.getItem("token");
  let response;
  try {
    response = await fetch(`${baseUrl.replace(/\/$/, "")}${path}`, {
      method: "POST",
      signal,
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: formData,
    });
  } catch (error) {
    if (error.name === "AbortError") throw error;
    throw new Error(
      "Could not reach the FactoryMatch server. Check that the backend is running and try again.",
      { cause: error },
    );
  }
  const text = await response.text();
  let payload = null;
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = null;
    }
  }
  if (!response.ok) {
    const error = new Error(payload?.error || `Request failed (${response.status})`);
    error.status = response.status;
    throw error;
  }
  return payload;
}



// FAC-40: Quotation revision and withdrawal.

export function getInvitationQuotation(invitationId, { signal } = {}) {
  return request(
    `/api/manufacturer/invitations/${invitationId}/quotation`,
    { signal }
  );
}

export function submitInvitationQuotation(invitationId, body) {
  return request(
    `/api/manufacturer/invitations/${invitationId}/quotation`,
    { method: "POST", body }
  );
}

export function withdrawInvitationQuotation(invitationId, expectedVersion) {
  return request(
    `/api/manufacturer/invitations/${invitationId}/quotation/withdraw`,
    {
      method: "PATCH",
      body: { expected_version: expectedVersion },
    }
  );
}

export function getManufacturerQuotationHistory(invitationId, { signal } = {}) {
  return request(
    `/api/manufacturer/invitations/${invitationId}/quotation/history`,
    { signal }
  );
}

export function getBuyerQuotationHistory(
  rfqId,
  { signal, accessToken, baseUrl } = {}
) {
  return request(
    `/api/rfqs/${rfqId}/quotations/history`,
    { signal, accessToken, baseUrl }
  );
}
// FAC-39: Order dashboard and performance reporting.
export function getOrderDashboard(
  filters = {},
  { accessToken, signal } = {}
) {
  const params = new URLSearchParams();

  for (const name of ["from", "to", "status"]) {
    if (filters[name]) {
      params.set(name, filters[name]);
    }
  }

  const query = params.toString();

  return request(
    `/api/dashboard/orders${query ? `?${query}` : ""}`,
    { accessToken, signal }
  );
}