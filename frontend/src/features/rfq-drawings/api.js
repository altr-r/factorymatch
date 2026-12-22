// 2.2 Technical Drawing API calls.
import { request, requestForm } from '../../services/api.js'

export function listRFQDrawings(rfqId) {
  return request(`/api/rfqs/${rfqId}/drawings`);
}

export function uploadRFQDrawing(rfqId, file, name, note) {
  const form = new FormData();
  form.append("file", file);
  form.append("name", name);
  if (note) form.append("note", note);
  return requestForm(`/api/buyer/rfqs/${rfqId}/drawings`, form);
}

export function getRFQDrawingDownloadUrl(rfqId, drawingId) {
  return request(`/api/rfqs/${rfqId}/drawings/${drawingId}/download-url`);
}
