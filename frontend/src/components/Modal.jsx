import { useId, useLayoutEffect, useRef } from 'react'

// <dialog> bawaan browser sudah mengurus Escape, fokus di dalam jendela, dan pengembalian fokus saat ditutup
export default function Modal({ title, subtitle, onClose, children }) {
  const ref = useRef(null)
  const titleId = useId()

  useLayoutEffect(() => {
    const dialog = ref.current
    dialog.showModal()
    return () => dialog.close()
  }, [])

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      // StrictMode menutup lalu membuka lagi, jadi event close saat jendela masih terbuka diabaikan
      onClose={(e) => !e.currentTarget.open && onClose()}
      className="m-auto w-[calc(100%-2rem)] max-w-md max-h-[calc(100dvh-2rem)] overflow-y-auto overscroll-contain bg-white rounded-2xl shadow-xl backdrop:bg-black/50"
    >
      <div className="p-6 border-b border-gray-100">
        <h2 id={titleId} className="text-xl font-bold text-gray-800">{title}</h2>
        <p className="text-gray-500 text-sm mt-1">{subtitle}</p>
      </div>
      {children}
    </dialog>
  )
}
