import { useState } from 'react'
import { createBooking } from '../api/bookings'

export default function BookingModal({ service, onClose, onSuccess }) {
  const [form, setForm] = useState({
    booking_date: '',
    booking_time: '',
    duration: service.duration,
  })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (e) => {
    e.preventDefault()
    setLoading(true)
    setError('')
    try {
      await createBooking({ ...form, service_id: service.id, duration: Number(form.duration) })
      onSuccess()
    } catch (err) {
      setError(err.response?.data?.message || 'Gagal membuat booking')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div className="bg-white rounded-2xl w-full max-w-md shadow-xl">
        <div className="p-6 border-b border-gray-100">
          <h2 className="text-xl font-bold text-gray-800">Booking Jasa</h2>
          <p className="text-gray-500 text-sm mt-1">{service.name}</p>
        </div>
        <form onSubmit={handleSubmit} className="p-6 space-y-4">
          {error && (
            <div className="bg-red-50 text-red-600 text-sm p-3 rounded-lg">{error}</div>
          )}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Tanggal</label>
            <input
              type="date"
              className="input-field"
              min={new Date().toISOString().split('T')[0]}
              value={form.booking_date}
              onChange={(e) => setForm({ ...form, booking_date: e.target.value })}
              required
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Jam Mulai</label>
            <input
              type="time"
              className="input-field"
              value={form.booking_time}
              onChange={(e) => setForm({ ...form, booking_time: e.target.value })}
              required
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Durasi (menit)</label>
            <input
              type="number"
              className="input-field"
              min={30}
              value={form.duration}
              onChange={(e) => setForm({ ...form, duration: e.target.value })}
              required
            />
          </div>
          <div className="bg-blue-50 rounded-lg p-3 text-sm text-blue-700">
            <div className="flex justify-between">
              <span>Harga per sesi</span>
              <span className="font-semibold">Rp {Number(service.price).toLocaleString('id-ID')}</span>
            </div>
          </div>
          <div className="flex gap-3 pt-2">
            <button type="button" onClick={onClose} className="btn-secondary flex-1">Batal</button>
            <button type="submit" disabled={loading} className="btn-primary flex-1">
              {loading ? 'Memproses...' : 'Konfirmasi Booking'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
