import api from './axios'
export const createBooking    = (data) => api.post('/booking', data)
export const getMyBookings    = ()     => api.get('/booking')
export const updateBookingStatus = (id, status) => api.put(`/booking/${id}/status`, { status })
export const getIncomingBookings = () => api.get('/booking/incoming')
export const updateBookingDuration = (id, duration) => api.put(`/booking/${id}/duration`, { duration })
