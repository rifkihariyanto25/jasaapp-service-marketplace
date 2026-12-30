import { useState } from 'react'
import { createReview } from '../api/reviews'
import Modal from './Modal'

export default function ReviewModal({ booking, onClose, onSuccess }) {
  const [form, setForm] = useState({ rating: 0, comment: '' })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (e) => {
    e.preventDefault()
    setLoading(true)
    setError('')
    try {
      await createReview({ ...form, service_id: booking.service_id })
      onSuccess()
    } catch (err) {
      setError(err.response?.data?.message || 'Gagal mengirim ulasan')
      setLoading(false)
    }
  }

  return (
    <Modal title="Beri Ulasan" subtitle={booking.service?.name} onClose={onClose}>
      <form onSubmit={handleSubmit} className="p-6 space-y-4">
        {error && (
          <div role="alert" className="bg-red-50 text-red-700 text-sm p-3 rounded-lg">{error}</div>
        )}
        <fieldset className="min-w-0">
          <legend className="block text-sm font-medium text-gray-700 mb-1">Nilai (1 buruk, 5 sangat baik)</legend>
          <div className="grid grid-cols-5 gap-2">
            {[1, 2, 3, 4, 5].map((n) => (
              <label key={n} className="relative cursor-pointer">
                <input type="radio" name="rating" value={n} required className="peer sr-only"
                  checked={form.rating === n} onChange={() => setForm({ ...form, rating: n })} />
                <span className="flex items-center justify-center min-h-[44px] rounded-lg border border-gray-300 text-gray-800 font-medium hover:border-blue-600 peer-checked:bg-blue-600 peer-checked:border-blue-600 peer-checked:text-white peer-focus-visible:ring-2 peer-focus-visible:ring-offset-2 peer-focus-visible:ring-blue-500">
                  {n}
                </span>
              </label>
            ))}
          </div>
        </fieldset>
        <div>
          <label htmlFor="comment" className="block text-sm font-medium text-gray-700 mb-1">Komentar (boleh kosong)</label>
          <textarea id="comment" rows={4} className="input-field resize-none"
            value={form.comment} onChange={(e) => setForm({ ...form, comment: e.target.value })} />
        </div>
        <div className="flex gap-3 pt-2">
          <button type="button" onClick={onClose} className="btn-secondary flex-1">Batal</button>
          <button type="submit" disabled={loading} className="btn-primary flex-1">
            {loading ? 'Mengirim...' : 'Kirim ulasan'}
          </button>
        </div>
      </form>
    </Modal>
  )
}
