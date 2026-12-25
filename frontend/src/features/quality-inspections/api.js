import { request, requestForm } from '../../services/api.js'

function id(value) {
  if (!/^[1-9]\d*$/.test(String(value))) throw new Error('Invalid record ID.')
  return value
}

export async function listInspections(orderId, options) {
  const data = await request(`/api/orders/${id(orderId)}/inspections`, options)
  if (!Array.isArray(data)) throw new Error('Unexpected inspection list.')
  return data
}

export function createInspection(orderId, formData, options) {
  return requestForm(`/api/orders/${id(orderId)}/inspections`, formData, options)
}

export function flagQualityIssue(orderId, inspectionId, issueId, body, options) {
  return request(`/api/orders/${id(orderId)}/inspections/${id(inspectionId)}/issues/${id(issueId)}/flag`, {
    ...options, body, method: 'POST',
  })
}

export function resolveQualityIssue(orderId, inspectionId, issueId, body, options) {
  return request(`/api/orders/${id(orderId)}/inspections/${id(inspectionId)}/issues/${id(issueId)}/resolve`, {
    ...options, body, method: 'POST',
  })
}

export function closeQualityIssue(orderId, inspectionId, issueId, body, options) {
  return request(`/api/orders/${id(orderId)}/inspections/${id(inspectionId)}/issues/${id(issueId)}/close`, {
    ...options, body, method: 'POST',
  })
}

export function getInspectionPhotoViewUrl(orderId, inspectionId, photoId, options) {
  return request(`/api/orders/${id(orderId)}/inspections/${id(inspectionId)}/photos/${id(photoId)}/view-url`, options)
}
