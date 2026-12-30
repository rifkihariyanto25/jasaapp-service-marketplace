export const formatRupiah = (amount) =>
  'Rp ' + Number(amount).toLocaleString('id-ID')

export const formatDate = (dateStr) =>
  new Date(dateStr).toLocaleDateString('id-ID', {
    day: 'numeric', month: 'long', year: 'numeric'
  })

// Format sv-SE menghasilkan YYYY-MM-DD, sesuai atribut min pada input tanggal
export const todayWIB = () =>
  new Date().toLocaleDateString('sv-SE', { timeZone: 'Asia/Jakarta' })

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
