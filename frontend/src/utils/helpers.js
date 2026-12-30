export const formatRupiah = (amount) =>
  'Rp ' + Number(amount).toLocaleString('id-ID')

export const formatDate = (dateStr) =>
  new Date(dateStr).toLocaleDateString('id-ID', {
    day: 'numeric', month: 'long', year: 'numeric'
  })

// Format sv-SE menghasilkan YYYY-MM-DD, sesuai atribut min pada input tanggal
export const todayWIB = () =>
  new Date().toLocaleDateString('sv-SE', { timeZone: 'Asia/Jakarta' })

// Urutan tampil Senin sampai Minggu, angka mengikuti Date.getDay() (0 = Minggu)
export const DAYS = [
  [1, 'Senin'], [2, 'Selasa'], [3, 'Rabu'], [4, 'Kamis'],
  [5, 'Jumat'], [6, 'Sabtu'], [0, 'Minggu'],
]

const STATUS_LABELS = {
  pending: 'Menunggu',
  confirmed: 'Diterima',
  completed: 'Selesai',
  cancelled: 'Dibatalkan',
  success: 'Lunas',
  failed: 'Gagal',
}

export const statusLabel = (status) => STATUS_LABELS[status] ?? status

export const roleLabel = (role) => (role === 'provider' ? 'Penyedia' : 'Pengguna')

export const statusColor = (status) => {
  const map = {
    pending:   'bg-yellow-100 text-yellow-700',
    confirmed: 'bg-blue-100 text-blue-700',
    completed: 'bg-green-100 text-green-700',
    cancelled: 'bg-red-100 text-red-700',
    success:   'bg-green-100 text-green-700',
    failed:    'bg-red-100 text-red-700',
  }
  return map[status] ?? 'bg-gray-100 text-gray-700'
}
