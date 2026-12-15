export function rfqPublishChecks(rfq = {}) {
  const deadline = rfq.deadline ? new Date(rfq.deadline) : null
  return [
    ['RFQ title', Boolean(rfq.title?.trim())],
    ['Manufacturing process', Boolean(rfq.process?.trim())],
    ['Material', Boolean(rfq.material?.trim())],
    ['Quantity greater than zero', Number(rfq.quantity) > 0],
    ['Dimensions', Boolean(rfq.dimensions?.trim())],
    ['Tolerances or special instructions', Boolean(rfq.tolerances?.trim() || rfq.special_instructions?.trim())],
    ['Delivery location', Boolean(rfq.delivery_location?.trim())],
    ['Future quotation deadline', Boolean(deadline && Number.isFinite(deadline.getTime()) && deadline > new Date())],
  ]
}

