import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { roleLabel } from '../utils/helpers'

export default function Navbar() {
  const { user, isAuthenticated, logoutCtx } = useAuth()
  const navigate = useNavigate()

  const handleLogout = () => {
    logoutCtx()
    navigate('/login')
  }

  return (
    <nav className="bg-white border-b border-gray-200 sticky top-0 z-50">
      <div className="max-w-6xl mx-auto px-4 h-16 flex items-center justify-between">
        <Link to="/" className="text-xl font-bold text-blue-600">
          JasaApp
        </Link>

        <div className="flex items-center gap-6">
          <Link to="/" className="hidden md:block text-gray-600 hover:text-blue-600 transition-colors">
            Jasa
          </Link>
          {isAuthenticated && (
            <Link to="/dashboard" className="py-3 text-gray-600 hover:text-blue-600 transition-colors">
              Dashboard
            </Link>
          )}
        </div>

        <div className="flex items-center gap-3">
          {isAuthenticated ? (
            <>
              <span className="text-sm text-gray-500 hidden md:block">
                Halo, <span className="font-medium text-gray-700">{user?.name}</span>
              </span>
              <span className={`badge hidden md:inline-flex ${user?.role === 'provider' ? 'bg-green-100 text-green-700' : 'bg-blue-100 text-blue-700'}`}>
                {roleLabel(user?.role)}
              </span>
              <button onClick={handleLogout} className="btn-secondary text-sm">
                Keluar
              </button>
            </>
          ) : (
            <>
              <Link to="/login" className="btn-secondary text-sm">Masuk</Link>
              <Link to="/register" className="btn-primary text-sm">Daftar</Link>
            </>
          )}
        </div>
      </div>
    </nav>
  )
}
