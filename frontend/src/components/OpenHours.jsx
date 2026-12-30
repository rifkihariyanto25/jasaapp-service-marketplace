import { DAYS } from '../utils/helpers'

const TIMES = Array.from({ length: 48 }, (_, i) =>
  `${String(Math.floor(i / 2)).padStart(2, '0')}:${i % 2 ? '30' : '00'}`
)

// Tutup "00:00" berarti buka sampai tengah malam, jadi ditampilkan sebagai 24:00 di akhir
function TimeSelect({ value, onChange, label, closing }) {
  const times = closing ? [...TIMES.slice(1), '00:00'] : TIMES
  return (
    <select className="input-field !w-auto !px-2 bg-white" aria-label={label} value={value}
      onChange={(e) => onChange(e.target.value)}>
      {!times.includes(value) && <option>{value}</option>}
      {times.map((t) => (
        <option key={t} value={t}>{closing && t === '00:00' ? '24:00' : t}</option>
      ))}
    </select>
  )
}

export default function OpenHours({ hours, onChange }) {
  const update = (day, patch) =>
    onChange(hours.map((h) => (h.day === day ? { ...h, ...patch } : h)))

  const toggle = (day, open) =>
    onChange(
      open
        ? [...hours, { day, open: '08:00', close: '17:00' }]
        : hours.filter((h) => h.day !== day)
    )

  return (
    <fieldset className="min-w-0">
      <legend className="block text-sm font-medium text-gray-700 mb-1">Jam buka (WIB)</legend>
      <p className="text-sm text-gray-500 mb-2">
        Hari yang tidak dicentang berarti tutup.
      </p>
      <div className="space-y-2">
        {DAYS.map(([day, name]) => {
          const h = hours.find((x) => x.day === day)
          return (
            <div key={day} className="flex flex-wrap items-center gap-x-2 gap-y-1 min-h-[44px]">
              <label className="flex items-center gap-2 w-[84px] min-h-[44px] text-gray-700 cursor-pointer">
                <input type="checkbox" className="w-5 h-5" checked={!!h}
                  onChange={(e) => toggle(day, e.target.checked)} />
                {name}
              </label>
              {h ? (
                <div className="flex items-center gap-1.5">
                  <TimeSelect label={`Jam buka ${name}`} value={h.open}
                    onChange={(open) => update(day, { open })} />
                  <span className="text-gray-500">s.d.</span>
                  <TimeSelect closing label={`Jam tutup ${name}`} value={h.close}
                    onChange={(close) => update(day, { close })} />
                </div>
              ) : (
                <span className="text-gray-500">Tutup</span>
              )}
            </div>
          )
        })}
      </div>
    </fieldset>
  )
}
