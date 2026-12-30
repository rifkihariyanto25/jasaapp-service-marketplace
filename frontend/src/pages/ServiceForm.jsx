import { useState, useEffect } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import OpenHours from '../components/OpenHours'
import { createService, getService, updateService } from '../api/services'

const CATEGORIES = ['Otomotif', 'Teknologi', 'Kebersihan', 'Pendidikan', 'Kesehatan', 'Lainnya']

export default function ServiceForm() {
  const { id } = useParams()
  const isEdit = !!id
  const navigate = useNavigate()
  const [form, setForm] = useState({
    name: '', description: '', category: 'teknologi', price: '', duration: 60,
    hours: [1, 2, 3, 4, 5, 6].map((day) => ({ day, open: '08:00', close: '17:00' })),
  })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (isEdit) {
      getService(id).then((res) => {
        const s = res.data.data
        setForm({ name: s.name, description: s.description, category: s.category.toLowerCase(), price: s.price, duration: s.duration, hours: s.hours })
      }).catch(() => setError('Gagal memuat jasa. Muat ulang halaman sebelum mengubahnya.'))
    }
  }, [id, isEdit])

  const handleSubmit = async (e) => {
    e.preventDefault()
    if (form.hours.length === 0) {
      setError('Pilih minimal satu hari buka')
      return
    }
    setLoading(true)
    setError('')
    try {
      const payload = { ...form, price: Number(form.price), duration: Number(form.duration) }
      if (isEdit) await updateService(id, payload)
      else await createService(payload)
      navigate('/dashboard')
    } catch (err) {
      setError(err.response?.data?.message || 'Gagal menyimpan jasa')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="max-w-2xl mx-auto px-4 py-8">
      <button onClick={() => navigate(-1)} className="text-blue-600 text-sm mb-4 hover:underline">
        ← Kembali
      </button>
      <div className="card">
        <h1 className="text-2xl font-bold text-gray-900 mb-6">
          {isEdit ? 'Edit Jasa' : 'Tambah Jasa Baru'}
        </h1>

        {error && (
          <div role="alert" className="bg-red-50 text-red-700 text-sm p-3 rounded-lg mb-4">{error}</div>
        )}

        <form onSubmit={handleSubmit} className="space-y-5">
          <div>
            <label htmlFor="name" className="block text-sm font-medium text-gray-700 mb-1">Nama Jasa</label>
            <input id="name" type="text" className="input-field" placeholder="Contoh: Servis AC" value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })} required />
          </div>

          <div>
            <label htmlFor="description" className="block text-sm font-medium text-gray-700 mb-1">Deskripsi</label>
            <textarea id="description" className="input-field resize-none" rows={3} placeholder="Apa saja yang termasuk dalam jasa ini?"
              value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
          </div>

          <div role="group" aria-labelledby="category-label">
            <span id="category-label" className="block text-sm font-medium text-gray-700 mb-2">Kategori</span>
            <div className="flex flex-wrap gap-2">
              {CATEGORIES.map((cat) => (
                <button key={cat} type="button" aria-pressed={form.category === cat.toLowerCase()}
                  onClick={() => setForm({ ...form, category: cat.toLowerCase() })}
                  className={`px-4 min-h-[44px] rounded-full text-sm font-medium border transition-colors ${
                    form.category === cat.toLowerCase()
                      ? 'bg-blue-600 text-white border-blue-600'
                      : 'border-gray-300 text-gray-600 hover:border-blue-400'
                  }`}
                >
                  {cat}
                </button>
              ))}
            </div>
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label htmlFor="price" className="block text-sm font-medium text-gray-700 mb-1">Harga (Rp)</label>
              <input id="price" type="number" className="input-field" placeholder="50000" min={0} value={form.price}
                onChange={(e) => setForm({ ...form, price: e.target.value })} required />
            </div>
            <div>
              <label htmlFor="duration" className="block text-sm font-medium text-gray-700 mb-1">Perkiraan durasi (menit)</label>
              <input id="duration" type="number" className="input-field" placeholder="60" min={1} value={form.duration}
                onChange={(e) => setForm({ ...form, duration: e.target.value })} required />
            </div>
          </div>

          <OpenHours hours={form.hours} onChange={(hours) => setForm({ ...form, hours })} />

          <button type="submit" disabled={loading} className="btn-primary w-full py-3">
            {loading ? 'Menyimpan...' : isEdit ? 'Simpan Perubahan' : 'Tambah Jasa'}
          </button>
        </form>
      </div>
    </div>
  )
}
