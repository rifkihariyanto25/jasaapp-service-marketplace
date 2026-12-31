import { useState, useEffect } from 'react'
import { getServices } from '../api/services'
import ServiceCard from '../components/ServiceCard'

const CATEGORIES = ['Semua', 'Otomotif', 'Teknologi', 'Kebersihan', 'Pendidikan', 'Kesehatan', 'Lainnya']

export default function Home() {
  const [services, setServices] = useState([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(false)
  const [search, setSearch] = useState('')
  const [filter, setFilter] = useState({ category: 'Semua', search: '', page: 1 })
  const { category, page } = filter

  // Tunggu pengguna berhenti mengetik sebelum mencari ke server
  useEffect(() => {
    const timer = setTimeout(() => {
      const text = search.trim()
      setFilter((f) => (f.search === text ? f : { ...f, search: text, page: 1 }))
    }, 300)
    return () => clearTimeout(timer)
  }, [search])

  useEffect(() => {
    let active = true
    const fetchServices = async () => {
      setLoading(true)
      setError(false)
      try {
        const res = await getServices({
          page: filter.page,
          category: filter.category === 'Semua' ? undefined : filter.category,
          search: filter.search || undefined,
        })
        if (!active) return
        const list = res.data.data || []
        setTotal(res.data.total)
        // Jasa baru bisa menggeser halaman, jadi yang sudah tampil tidak ditambahkan lagi
        setServices((prev) =>
          filter.page === 1 ? list : [...prev, ...list.filter((s) => !prev.some((p) => p.id === s.id))]
        )
      } catch {
        if (active) setError(true)
      } finally {
        if (active) setLoading(false)
      }
    }
    fetchServices()
    return () => { active = false }
  }, [filter])

  return (
    <div className="max-w-6xl mx-auto px-4 py-8">
      {/* Hero */}
      <div className="text-center mb-10">
        <h1 className="text-4xl font-bold text-gray-900 mb-3">
          Cari dan pesan jasa
        </h1>
        <p className="text-gray-500 text-lg max-w-xl mx-auto">
          Pilih jasanya, lihat jam yang masih kosong, lalu pesan.
        </p>
        <div className="mt-6 max-w-lg mx-auto">
          <input
            type="search"
            aria-label="Cari jasa"
            className="input-field text-base py-3 px-5 shadow-sm"
            placeholder="Cari jasa..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
      </div>

      {/* Category Filter */}
      <div className="flex gap-2 flex-wrap mb-8">
        {CATEGORIES.map((cat) => (
          <button
            key={cat}
            aria-pressed={category === cat}
            onClick={() => setFilter((f) => ({ ...f, category: cat, page: 1 }))}
            className={`px-4 min-h-[44px] rounded-full text-sm font-medium transition-colors ${
              category === cat
                ? 'bg-blue-600 text-white'
                : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
            }`}
          >
            {cat}
          </button>
        ))}
      </div>

      {/* Services Grid */}
      {loading && page === 1 ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
          {[...Array(6)].map((_, i) => (
            <div key={i} className="card animate-pulse">
              <div className="h-4 bg-gray-200 rounded w-1/3 mb-3" />
              <div className="h-5 bg-gray-200 rounded w-2/3 mb-2" />
              <div className="h-4 bg-gray-200 rounded w-full mb-1" />
              <div className="h-4 bg-gray-200 rounded w-5/6" />
            </div>
          ))}
        </div>
      ) : error && page === 1 ? (
        <p role="alert" className="text-center py-20 text-red-700">
          Gagal memuat jasa. Periksa koneksi, lalu muat ulang halaman.
        </p>
      ) : services.length === 0 ? (
        <div className="text-center py-20 text-gray-500">
          <p className="text-lg">Tidak ada jasa ditemukan</p>
        </div>
      ) : (
        <>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
            {services.map((service) => (
              <ServiceCard key={service.id} service={service} />
            ))}
          </div>
          <div className="text-center mt-8">
            <p role="status" className="text-sm text-gray-600 mb-3">
              Menampilkan {services.length} dari {total} jasa
            </p>
            {error && (
              <p role="alert" className="text-sm text-red-700 mb-3">Gagal memuat jasa berikutnya.</p>
            )}
            {services.length < total && (
              <button
                onClick={() => !loading && setFilter((f) => ({ ...f, page: error ? f.page : f.page + 1 }))}
                aria-disabled={loading}
                className="btn-secondary"
              >
                {loading ? 'Memuat...' : error ? 'Coba lagi' : 'Muat lebih banyak'}
              </button>
            )}
          </div>
        </>
      )}
    </div>
  )
}
