import api from './axios'
export const createPayment = (data) => api.post('/payments', data)
export const getMyPayments = ()     => api.get('/payments')
