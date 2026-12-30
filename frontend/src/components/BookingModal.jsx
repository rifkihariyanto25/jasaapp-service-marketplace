import { useState } from 'react'
import { createBooking } from '../api/bookings'
import SlotPicker from './SlotPicker'
import { todayWIB } from '../utils/helpers'

export default function BookingModal({ service, onClose, onSuccess }) {
  const [form, setForm] = useState({
    booking_date: todayWIB(),
    booking_time: '',
  })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [refresh, setRefresh] = useState(0)

  const handleSubmit = async (e) => {
    e.preventDefault()
    setLoading(true)
    setError('')
    try {
      await createBooking({ ...form, service_id: service.id })
      onSuccess()
    } catch (err) {
      setError(err.response?.data?.message || 'Gagal membuat booking')
      setForm((f) => ({ ...f, booking_time: '' }))
      setRefresh((n) => n + 1)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div className="bg-white rounded-2xl w-full max-w-md max-h-full overflow-y-auto shadow-xl">
        <div className="p-6 border-b border-gray-100">
          <h2 className="text-xl font-bold text-gray-800">Booking Jasa</h2>
          <p className="text-gray-500 text-sm mt-1">{service.name}</p>
        </div>
        <form onSubmit={handleSubmit} className="p-6 space-y-4">
          {error && (
            <div role="alert" className="bg-red-50 text-red-600 text-sm p-3 rounded-lg">{error}</div>
          )}
          <div>
            <label htmlFor="booking-date" className="block text-sm font-medium text-gray-700 mb-1">Tanggal</label>
            <input id="booking-date"
              type="date"
              className="input-field"
              min={todayWIB()}
              value={form.booking_date}
              onChange={(e) => setForm({ booking_date: e.target.value, booking_time: '' })}
              required
            />
          </div>
          {form.booking_date && (
            <SlotPicker
              key={`${form.booking_date}-${refresh}`}
              serviceId={service.id}
              date={form.booking_date}
              value={form.booking_time}
              onChange={(booking_time) => setForm((f) => ({ ...f, booking_time }))}
            />
          )}
          <div className="bg-blue-50 rounded-lg p-3 text-sm text-blue-700">
            <div className="flex justify-between mb-1">
              <span>Perkiraan durasi</span>
              <span className="font-semibold">{service.duration} menit</span>
            </div>
            <div className="flex justify-between">
              <span>Harga per sesi</span>
              <span className="font-semibold">Rp {Number(service.price).toLocaleString('id-ID')}</span>
            </div>
          </div>
          <div className="flex gap-3 pt-2">
            <button type="button" onClick={onClose} className="btn-secondary flex-1">Batal</button>
            <button type="submit" disabled={loading || !form.booking_time} className="btn-primary flex-1">
              {loading ? 'Memproses...' : 'Konfirmasi Booking'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
