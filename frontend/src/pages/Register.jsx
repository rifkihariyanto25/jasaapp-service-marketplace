import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { register } from '../api/auth'
import { useAuth } from '../context/AuthContext'
import { roleLabel } from '../utils/helpers'

export default function Register() {
  const [form, setForm] = useState({ name: '', email: '', password: '', role: 'user' })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const { loginCtx } = useAuth()
  const navigate = useNavigate()

  const handleSubmit = async (e) => {
    e.preventDefault()
    setLoading(true)
    setError('')
    try {
      const res = await register(form)
      const { token, user } = res.data.data
      loginCtx(user, token)
      navigate('/')
    } catch (err) {
      setError(err.response?.data?.message || 'Registrasi gagal')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 flex items-center justify-center p-4">
      <div className="bg-white rounded-2xl shadow-lg w-full max-w-md p-8">
        <div className="text-center mb-8">
          <h1 className="text-3xl font-bold text-blue-600">JasaApp</h1>
          <p className="text-gray-500 mt-2">Buat akun baru</p>
        </div>
        {error && <div role="alert" className="bg-red-50 border border-red-200 text-red-700 text-sm p-3 rounded-lg mb-4">{error}</div>}
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label htmlFor="name" className="block text-sm font-medium text-gray-700 mb-1">Nama Lengkap</label>
            <input id="name" autoComplete="name" type="text" className="input-field" placeholder="Nama kamu"
              value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
          </div>
          <div>
            <label htmlFor="email" className="block text-sm font-medium text-gray-700 mb-1">Email</label>
            <input id="email" autoComplete="email" type="email" className="input-field" placeholder="email@contoh.com"
              value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} required />
          </div>
          <div>
            <label htmlFor="password" className="block text-sm font-medium text-gray-700 mb-1">Password</label>
            <input id="password" autoComplete="new-password" minLength={6} type="password" className="input-field" placeholder="Minimal 6 karakter"
              value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} required />
          </div>
          <div role="group" aria-labelledby="role-label">
            <span id="role-label" className="block text-sm font-medium text-gray-700 mb-2">Daftar sebagai</span>
            <div className="grid grid-cols-2 gap-3">
              {['user', 'provider'].map((r) => (
                <button key={r} type="button" aria-pressed={form.role === r} onClick={() => setForm({ ...form, role: r })}
                  className={`border-2 rounded-lg p-3 text-sm font-medium transition-all ${
                    form.role === r ? 'border-blue-500 bg-blue-50 text-blue-700' : 'border-gray-200 text-gray-600 hover:border-gray-300'
                  }`}>
                  {roleLabel(r)}
                </button>
              ))}
            </div>
            <p className="text-xs text-gray-500 mt-1">{form.role === 'provider' ? 'Kamu bisa menawarkan jasa' : 'Kamu bisa memesan jasa'}</p>
          </div>
          <button type="submit" disabled={loading} className="btn-primary w-full py-2.5 mt-2">
            {loading ? 'Memproses...' : 'Daftar'}
          </button>
        </form>
        <p className="text-center text-sm text-gray-500 mt-6">
          Sudah punya akun?{' '}
          <Link to="/login" className="text-blue-600 font-medium hover:underline">Masuk</Link>
        </p>
      </div>
    </div>
  )
}
