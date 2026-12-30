import { useState, useEffect } from 'react'
import { Link, useParams, useNavigate } from 'react-router-dom'
import { getService } from '../api/services'
import { getServiceReviews } from '../api/reviews'
import { useAuth } from '../context/AuthContext'
import BookingModal from '../components/BookingModal'
import { DAYS, formatRupiah, formatDate, statusColor } from '../utils/helpers'

export default function ServiceDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { isAuthenticated } = useAuth()
  const [service, setService] = useState(null)
  const [reviews, setReviews] = useState({ reviews: [], avg_rating: 0, total_reviews: 0 })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [showBooking, setShowBooking] = useState(false)
  const [bookingSuccess, setBookingSuccess] = useState(false)

  useEffect(() => {
    const fetch = async () => {
      try {
        const [sRes, rRes] = await Promise.all([
          getService(id),
          getServiceReviews(id),
        ])
        setService(sRes.data.data)
        setReviews(rRes.data.data)
      } catch (err) {
        setError(err.response?.status === 404
          ? 'Jasa ini tidak ditemukan atau sudah dihapus.'
          : 'Gagal memuat jasa. Periksa koneksi, lalu muat ulang halaman.')
      } finally {
        setLoading(false)
      }
    }
    fetch()
  }, [id])

  if (loading) return (
    <div className="max-w-3xl mx-auto px-4 py-12 text-center text-gray-500">Memuat...</div>
  )
  if (!service) return (
    <div className="max-w-3xl mx-auto px-4 py-12 text-center">
      <p role="alert" className="text-gray-700 mb-6">{error}</p>
      <Link to="/" className="btn-primary">Lihat daftar jasa</Link>
    </div>
  )

  const handleBookingSuccess = () => {
    setShowBooking(false)
    setBookingSuccess(true)
  }

  return (
    <div className="max-w-3xl mx-auto px-4 py-8">
      <button onClick={() => navigate(-1)} className="text-blue-600 text-sm mb-4 hover:underline">
        ← Kembali
      </button>

      <div className="card mb-6">
        <div className="flex items-start justify-between mb-4">
          <div>
            <span className="badge bg-blue-100 text-blue-700 mb-2 inline-block">{service.category}</span>
            <h1 className="text-2xl font-bold text-gray-900">{service.name}</h1>
            <p className="text-gray-500 text-sm mt-1">oleh {service.user?.name}</p>
          </div>
          <div className="text-right">
            <div className="text-2xl font-bold text-blue-600">{formatRupiah(service.price)}</div>
            <div className="text-sm text-gray-500">/{service.duration} menit</div>
          </div>
        </div>
        <p className="text-gray-700 leading-relaxed mb-6">{service.description}</p>

        <h2 className="font-semibold text-gray-800 mb-2">Jam buka (WIB)</h2>
        <dl className="text-sm text-gray-600 mb-6 max-w-xs">
          {DAYS.map(([day, name]) => {
            const h = service.hours?.find((x) => x.day === day)
            return (
              <div key={day} className="flex justify-between py-0.5">
                <dt>{name}</dt>
                <dd>{h ? `${h.open} sampai ${h.close === '00:00' ? '24:00' : h.close}` : 'Tutup'}</dd>
              </div>
            )
          })}
        </dl>

        {bookingSuccess ? (
          <div role="status" className="bg-green-50 border border-green-200 text-green-700 p-4 rounded-lg text-center">
            Booking berhasil dibuat. Lihat detailnya di Dashboard.
          </div>
        ) : (
          <button
            onClick={() => isAuthenticated ? setShowBooking(true) : navigate('/login')}
            className="btn-primary w-full py-3 text-base"
          >
            {isAuthenticated ? 'Pesan Sekarang' : 'Masuk untuk Memesan'}
          </button>
        )}
      </div>

      {/* Reviews */}
      <div className="card">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-bold text-gray-800">Ulasan</h2>
          <div className="flex items-center gap-2">
            <span aria-hidden="true" className="text-yellow-500 text-xl">★</span>
            <span className="font-bold">{Number(reviews.avg_rating).toFixed(1)}</span>
            <span className="text-gray-500 text-sm">({reviews.total_reviews} ulasan)</span>
          </div>
        </div>

        {reviews.reviews?.length === 0 ? (
          <p className="text-gray-500 text-sm text-center py-6">Belum ada ulasan</p>
        ) : (
          <div className="space-y-4">
            {reviews.reviews?.map((r) => (
              <div key={r.id} className="border-b border-gray-50 pb-4 last:border-0">
                <div className="flex items-center justify-between mb-1">
                  <span className="font-medium text-gray-700">{r.user?.name}</span>
                  <div className="flex gap-0.5" role="img" aria-label={`${r.rating} dari 5 bintang`}>
                    {[...Array(5)].map((_, i) => (
                      <span key={i} className={i < r.rating ? 'text-yellow-400' : 'text-gray-200'}>★</span>
                    ))}
                  </div>
                </div>
                <p className="text-gray-600 text-sm">{r.comment}</p>
                <span className="text-gray-500 text-xs">{formatDate(r.created_at)}</span>
              </div>
            ))}
          </div>
        )}
      </div>

      {showBooking && (
        <BookingModal
          service={service}
          onClose={() => setShowBooking(false)}
          onSuccess={handleBookingSuccess}
        />
      )}
    </div>
  )
}
