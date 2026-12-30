import { useState, useEffect } from 'react'
import { getSlots } from '../api/services'

export default function SlotPicker({ serviceId, date, value, onChange }) {
  const [slots, setSlots] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    let active = true
    getSlots(serviceId, date)
      .then((res) => active && setSlots(res.data.data || []))
      .catch(() => active && setError('Gagal memuat jadwal. Coba pilih tanggal lagi.'))
    return () => { active = false }
  }, [serviceId, date])

  let content
  if (error) content = <p className="text-sm text-red-600">{error}</p>
  else if (!slots) content = <p className="text-sm text-gray-500">Memuat jadwal...</p>
  else if (slots.length === 0) content = <p className="text-sm text-gray-600">Tutup di tanggal ini. Pilih tanggal lain.</p>
  else content = (
    <>
      <div className="grid grid-cols-4 gap-2">
        {slots.map((s) => {
          const free = s.status === 'available'
          const reason = s.status === 'past' ? 'sudah lewat' : 'terisi'
          return (
            <button
              key={s.time}
              type="button"
              disabled={!free}
              aria-pressed={value === s.time}
              aria-label={free ? s.time : `${s.time}, ${reason}`}
              onClick={() => onChange(s.time)}
              className={`min-h-[44px] rounded-lg border text-sm font-medium ${
                !free
                  ? 'bg-gray-100 border-gray-100 text-gray-500 line-through cursor-not-allowed'
                  : value === s.time
                    ? 'bg-blue-600 border-blue-600 text-white'
                    : 'border-gray-300 text-gray-800 hover:border-blue-600'
              }`}
            >
              {s.time}
            </button>
          )
        })}
      </div>
      <p className="text-sm text-gray-600 mt-2">
        {slots.some((s) => s.status === 'available')
          ? 'Jam abu-abu sudah terisi, sudah lewat, atau waktunya tidak cukup.'
          : 'Semua jam di tanggal ini penuh. Pilih tanggal lain.'}
      </p>
    </>
  )

  return (
    <fieldset className="min-w-0">
      <legend className="block text-sm font-medium text-gray-700 mb-1">Jam mulai (WIB)</legend>
      {content}
    </fieldset>
  )
}
