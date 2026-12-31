import { useState, useEffect, useCallback } from "react";
import {
  getIncomingBookings,
  updateBookingStatus,
  updateBookingDuration,
} from "../api/bookings";
import { updatePaymentStatus } from "../api/payments";
import { formatRupiah, formatDate, statusColor, statusLabel } from "../utils/helpers";

export default function IncomingBookings({ onLoad }) {
  const [bookings, setBookings] = useState(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(
    () =>
      getIncomingBookings()
        .then((res) => {
          const list = res.data.data || [];
          setBookings(list);
          onLoad(list);
          setError("");
        })
        .catch(() =>
          setError("Gagal memuat pesanan. Coba muat ulang halaman."),
        ),
    [onLoad],
  );

  useEffect(() => {
    load();
  }, [load]);

  const run = async (action, question) => {
    if (question && !confirm(question)) return;
    setBusy(true);
    try {
      await action();
    } catch (err) {
      alert(err.response?.data?.message || "Gagal menyimpan perubahan");
    }
    await load();
    setBusy(false);
  };

  if (error)
    return <div className="text-center py-12 text-red-700">{error}</div>;
  if (!bookings)
    return (
      <div className="text-center py-12 text-gray-500">Memuat pesanan...</div>
    );
  if (bookings.length === 0)
    return (
      <div className="text-center py-16 text-gray-500">
        Belum ada pesanan masuk
      </div>
    );

  return (
    <div className="space-y-4">
      {bookings.map((b) => {
        const paid = b.payment?.status === "success";
        const active = b.status === "pending" || b.status === "confirmed";
        return (
          <div key={b.id} className="card">
            <div className="flex items-center gap-2 mb-1">
              <h2 className="font-semibold text-gray-800">{b.service?.name}</h2>
              <span className={`badge ${statusColor(b.status)}`}>
                {statusLabel(b.status)}
              </span>
            </div>
            <p className="text-sm text-gray-700">
              {b.user?.name} ({b.user?.email})
            </p>
            <p className="text-sm text-gray-500">
              {formatDate(b.booking_date)}, {b.booking_time} WIB, {b.duration}{" "}
              menit
            </p>
            <p className="text-sm font-medium text-blue-600 mt-1">
              {formatRupiah(b.price || b.service?.price)}
            </p>
            {active && (
              <form
                key={b.duration}
                className="flex flex-wrap items-center gap-2 mt-3"
                onSubmit={(e) => {
                  e.preventDefault();
                  const minutes = Number(e.target.duration.value);
                  run(() => updateBookingDuration(b.id, minutes));
                }}
              >
                <label
                  htmlFor={`durasi-${b.id}`}
                  className="w-full sm:w-auto text-sm text-gray-700"
                >
                  Perkiraan durasi (menit)
                </label>
                <input
                  id={`durasi-${b.id}`}
                  name="duration"
                  type="number"
                  min={1}
                  max={1440}
                  required
                  defaultValue={b.duration}
                  className="input-field !w-24"
                />
                <button disabled={busy} className="btn-secondary text-sm">
                  Simpan durasi
                </button>
              </form>
            )}
            {b.payment && (
              <p className="text-sm text-gray-500 mt-1">
                Pembayaran:{" "}
                <span className={`badge ${statusColor(b.payment.status)}`}>
                  {statusLabel(b.payment.status)}
                </span>
              </p>
            )}
            <div className="flex flex-wrap gap-2 mt-4 empty:hidden">
              {b.status === "pending" && (
                <button
                  disabled={busy}
                  onClick={() =>
                    run(() => updateBookingStatus(b.id, "confirmed"))
                  }
                  className="btn-primary text-sm"
                >
                  Terima
                </button>
              )}
              {b.status === "confirmed" && (
                <button
                  disabled={busy}
                  onClick={() =>
                    run(
                      () => updateBookingStatus(b.id, "completed"),
                      "Tandai pesanan ini selesai? Status ini tidak bisa diubah lagi.",
                    )
                  }
                  className="btn-primary text-sm"
                >
                  Tandai selesai
                </button>
              )}
              {b.payment?.status === "pending" && (
                <>
                  <button
                    disabled={busy}
                    onClick={() =>
                      run(
                        () => updatePaymentStatus(b.payment.id, "success"),
                        `Uang ${formatRupiah(b.payment.amount)} sudah kamu terima?`,
                      )
                    }
                    className="btn-secondary text-sm"
                  >
                    Uang diterima
                  </button>
                  <button
                    disabled={busy}
                    onClick={() =>
                      run(
                        () => updatePaymentStatus(b.payment.id, "failed"),
                        "Tandai uang belum diterima? Pelanggan bisa membayar ulang.",
                      )
                    }
                    className="btn-secondary text-sm"
                  >
                    Belum diterima
                  </button>
                </>
              )}
              {active && !paid && (
                <button
                  disabled={busy}
                  onClick={() =>
                    run(
                      () => updateBookingStatus(b.id, "cancelled"),
                      b.status === "pending"
                        ? "Tolak pesanan ini?"
                        : "Batalkan pesanan ini?",
                    )
                  }
                  className="btn-danger text-sm"
                >
                  {b.status === "pending" ? "Tolak" : "Batalkan"}
                </button>
              )}
            </div>
          </div>
        );
      })}
    </div>
  );
}
