import { Link } from 'react-router-dom'

const categoryColors = {
  otomotif:   'bg-orange-100 text-orange-700',
  teknologi:  'bg-blue-100 text-blue-700',
  kebersihan: 'bg-green-100 text-green-700',
  pendidikan: 'bg-purple-100 text-purple-700',
  kesehatan:  'bg-red-100 text-red-700',
  default:    'bg-gray-100 text-gray-700',
}

export default function ServiceCard({ service }) {
  const colorClass = categoryColors[service.category?.toLowerCase()] ?? categoryColors.default

  return (
    <Link to={`/services/${service.id}`}>
      <div className="card hover:shadow-md transition-shadow cursor-pointer h-full flex flex-col">
        <div className="flex items-start justify-between mb-3">
          <span className={`badge ${colorClass}`}>{service.category}</span>
          <span className="text-lg font-bold text-blue-600">
            Rp {Number(service.price).toLocaleString('id-ID')}
          </span>
        </div>
        <h2 className="font-semibold text-gray-800 mb-1 text-lg">{service.name}</h2>
        <p className="text-gray-500 text-sm line-clamp-2 flex-1">{service.description}</p>
        <div className="mt-4 flex items-center justify-between text-sm text-gray-500">
          <span>{service.duration} menit</span>
          <span>oleh {service.user?.name ?? 'Penyedia'}</span>
        </div>
      </div>
    </Link>
  )
}
