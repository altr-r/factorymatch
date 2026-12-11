// API client for the FactoryMatch backend.
//
// TODO (code along):
//   - a request() wrapper using native fetch: base URL from VITE_API_URL,
//     JSON in/out, Bearer token from localStorage, throws on non-2xx with
//     the backend's {error} message. No Axios.
//   - one function per endpoint, grouped as below. Pages consume these
//     through TanStack Query (useQuery/useMutation), not useEffect.
//
// Backend ready:
//   C.1:  register, login, logout, getMe, getAccountStatus
//   C.2:  listAdminWorkshops(status), getAdminWorkshop(id),
//         verifyWorkshop(id, action, note),
//         listAdminUsers(role, status), updateAdminUserStatus(id, status)
//         (PATCH needs backend CORS Allow-Methods updated first)
//   1.1:  getBuyerProfile, createBuyerProfile, updateBuyerProfile,
//         listBuyerRFQs, listBuyerOrders
//         (history is empty until Module 2/3 or seeded rows exist)
//   1.2:  createWorkshop, getWorkshop, updateWorkshop,
//         getPublicWorkshop, getMyWorkshop,
//         uploadWorkshopPhoto, listWorkshopPhotos, deleteWorkshopPhoto
//   1.4:  searchWorkshops({process, material, district, keyword})
//   1.5:  listShortlist, addShortlist, removeShortlist,
//         listShortlistRecipients
//   3.3:  compareQuotations(rfqId)
//
// Backend not implemented yet; keep these pages as shells:
//   1.3 capability catalogue, all Module 2 (2.1-2.5),
//   3.1/3.2/3.4/3.5, all Module 4 (4.1-4.5).
