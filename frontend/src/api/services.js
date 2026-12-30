import api from './axios'
export const getServices   = (category = '') => api.get('/services', { params: category ? { category } : {} })
export const getService    = (id)  => api.get(`/services/${id}`)
export const createService = (data) => api.post('/services', data)
export const updateService = (id, data) => api.put(`/services/${id}`, data)
export const deleteService = (id) => api.delete(`/services/${id}`)
export const getMyServices = () => api.get('/user/services')
export const getSlots = (id, date) => api.get(`/services/${id}/slots`, { params: { date } })
