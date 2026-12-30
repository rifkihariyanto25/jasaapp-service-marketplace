import { Link } from 'react-router-dom'

export default function NotFound() {
  return (
    <div className="max-w-3xl mx-auto px-4 py-20 text-center">
      <h1 className="text-2xl font-bold text-gray-900 mb-2">Halaman tidak ditemukan</h1>
      <p className="text-gray-600 mb-6">Alamatnya salah atau halamannya sudah dipindahkan.</p>
      <Link to="/" className="btn-primary inline-block">Lihat daftar jasa</Link>
    </div>
  )
}
