import { useState, useEffect, useCallback } from "react";
import { Link } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import {
  getIncomingBookings,
  getMyBookings,
  updateBookingStatus,
} from "../api/bookings";
import { getMyPayments, createPayment } from "../api/payments";
import IncomingBookings from "../components/IncomingBookings";
import MyServices from "../components/MyServices";
import ReviewModal from "../components/ReviewModal";
import {
  formatRupiah,
  formatDate,
  roleLabel,
  statusColor,
  statusLabel,
} from "../utils/helpers";

const TABS = ["Booking Saya", "Pembayaran", "Pesanan Masuk", "Jasa Saya"];

export default function Dashboard() {
  const { user } = useAuth();
  const isProvider = user?.role === "provider";
  const [tab, setTab] = useState(isProvider ? 2 : 0);
  const [bookings, setBookings] = useState([]);
  const [payments, setPayments] = useState([]);
  const [incoming, setIncoming] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(false);
  const [reviewing, setReviewing] = useState(null);
  const [reviewed, setReviewed] = useState(false);

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const [bRes, pRes, iRes] = await Promise.all([
        getMyBookings(),
        getMyPayments(),
        isProvider ? getIncomingBookings() : null,
      ]);
      setBookings(bRes.data.data || []);
      setPayments(pRes.data.data || []);
      setIncoming(iRes?.data.data || []);
      setError(false);
    } catch {
      setError(true);
    } finally {
      setLoading(false);
    }
  }, [isProvider]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handleCancelBooking = async (id) => {
    if (!confirm("Batalkan booking ini?")) return;
    try {
      await updateBookingStatus(id, "cancelled");
      await loadData();
    } catch (err) {
      alert(err.response?.data?.message || "Gagal membatalkan");
    }
  };

  const handlePayment = async (bookingId) => {
    try {
      await createPayment({
        booking_id: bookingId,
        payment_method: "transfer bank",
      });
      await loadData();
      alert("Pembayaran tercatat, menunggu konfirmasi penyedia.");
    } catch (err) {
      alert(err.response?.data?.message || "Gagal membuat pembayaran");
    }
  };

  const canPay = (b) =>
    ["confirmed", "completed"].includes(b.status) &&
    (!b.payment || b.payment.status === "failed");
  const canCancel = (b) =>
    ["pending", "confirmed"].includes(b.status) &&
    b.payment?.status !== "success";
  // Penyedia melihat ringkasan pesanan masuk, pelanggan melihat booking miliknya
  const summary = isProvider ? incoming : bookings;
  const visibleTabs = isProvider ? TABS : TABS.slice(0, 2);

  return (
    <div className="max-w-5xl mx-auto px-4 py-8">
      {/* Header */}
      <div className="mb-8">
        <h1 className="text-2xl font-bold text-gray-900">Dashboard</h1>
        <p className="text-gray-500 mt-1">
          Halo, <span className="font-medium text-gray-700">{user?.name}</span>
          <span
            className={`badge ml-2 ${user?.role === "provider" ? "bg-green-100 text-green-700" : "bg-blue-100 text-blue-700"}`}
          >
            {roleLabel(user?.role)}
          </span>
        </p>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
        {[
          {
            label: isProvider ? "Pesanan Masuk" : "Total Booking",
            value: summary.length,
            color: "text-blue-600",
          },
          {
            label: "Menunggu",
            value: summary.filter((b) => b.status === "pending").length,
            color: "text-yellow-600",
          },
          {
            label: "Selesai",
            value: summary.filter((b) => b.status === "completed").length,
            color: "text-green-600",
          },
          {
            label: isProvider ? "Lunas" : "Pembayaran",
            value: isProvider
              ? incoming.filter((b) => b.payment?.status === "success").length
              : payments.length,
            color: "text-purple-600",
          },
        ].map((s) => (
          <div key={s.label} className="card text-center">
            <div className={`text-3xl font-bold ${s.color}`}>{s.value}</div>
            <div className="text-gray-500 text-sm mt-1">{s.label}</div>
          </div>
        ))}
      </div>

      {/* Tabs */}
      <div className="flex flex-wrap gap-1 bg-gray-100 rounded-xl p-1 mb-6 w-fit">
        {visibleTabs.map((t, i) => (
          <button
            key={t}
            aria-pressed={tab === i}
            onClick={() => setTab(i)}
            className={`px-5 min-h-[44px] rounded-lg text-sm font-medium transition-all ${
              tab === i
                ? "bg-white shadow text-blue-600"
                : "text-gray-600 hover:text-gray-800"
            }`}
          >
            {t}
          </button>
        ))}
      </div>

      {reviewed && (
        <div
          role="status"
          className="bg-green-50 text-green-800 text-sm p-3 rounded-lg mb-4"
        >
          Ulasan terkirim. Terima kasih.
        </div>
      )}

      {loading ? (
        <div className="text-center py-12 text-gray-500">Memuat data...</div>
      ) : error ? (
        <p role="alert" className="text-center py-12 text-red-700">
          Gagal memuat data. Periksa koneksi, lalu muat ulang halaman.
        </p>
      ) : (
        <>
          {/* Tab Bookings */}
          {tab === 0 && (
            <div className="space-y-4">
              {bookings.length === 0 ? (
                <div className="text-center py-16 text-gray-500">
                  <p>
                    Belum ada booking.{" "}
                    <Link to="/" className="text-blue-600 underline">
                      Cari jasa
                    </Link>
                  </p>
                </div>
              ) : (
                bookings.map((b) => (
                  <div key={b.id} className="card">
                    <div className="sm:flex sm:items-start sm:justify-between">
                      <div className="flex-1">
                        <div className="flex items-center gap-2 mb-1">
                          <h2 className="font-semibold text-gray-800">
                            {b.service?.name || "Jasa #" + b.service_id}
                          </h2>
                          <span className={`badge ${statusColor(b.status)}`}>
                            {statusLabel(b.status)}
                          </span>
                        </div>
                        <p className="text-sm text-gray-500">
                          {formatDate(b.booking_date)}, {b.booking_time} WIB,
                          sekitar {b.duration} menit
                        </p>
                        <p className="text-sm font-medium text-blue-600 mt-1">
                          {formatRupiah(b.price || b.service?.price)}
                        </p>
                        {b.status === "pending" && (
                          <p className="text-sm text-gray-500 mt-1">
                            Menunggu diterima penyedia
                          </p>
                        )}
                      </div>
                      <div className="flex flex-wrap gap-2 mt-4 empty:hidden sm:flex-col sm:mt-0 sm:ml-4">
                        {canCancel(b) && (
                          <button
                            onClick={() => handleCancelBooking(b.id)}
                            className="btn-danger text-sm"
                          >
                            Batalkan
                          </button>
                        )}
                        {canPay(b) && (
                          <button
                            onClick={() => handlePayment(b.id)}
                            className="btn-primary text-sm"
                          >
                            Bayar
                          </button>
                        )}
                        {b.status === "completed" && (
                          <button
                            onClick={() => {
                              setReviewed(false);
                              setReviewing(b);
                            }}
                            className="btn-secondary text-sm"
                          >
                            Beri ulasan
                          </button>
                        )}
                      </div>
                    </div>
                  </div>
                ))
              )}
            </div>
          )}

          {/* Tab Payments */}
          {tab === 1 && (
            <div className="space-y-4">
              {payments.length === 0 ? (
                <div className="text-center py-16 text-gray-500">
                  <p>Belum ada pembayaran</p>
                </div>
              ) : (
                payments.map((p) => (
                  <div
                    key={p.id}
                    className="card flex items-center justify-between"
                  >
                    <div>
                      <p className="font-semibold text-gray-800">
                        Booking #{p.booking_id}
                      </p>
                      <p className="text-sm text-gray-500">
                        {p.payment_method}, {formatDate(p.created_at)}
                      </p>
                    </div>
                    <div className="text-right">
                      <p className="font-bold text-gray-900">
                        {formatRupiah(p.amount)}
                      </p>
                      <span className={`badge ${statusColor(p.status)}`}>
                        {statusLabel(p.status)}
                      </span>
                    </div>
                  </div>
                ))
              )}
            </div>
          )}

          {/* Tab khusus penyedia */}
          {tab === 2 && isProvider && <IncomingBookings onLoad={setIncoming} />}
          {tab === 3 && isProvider && <MyServices />}
        </>
      )}

      {reviewing && (
        <ReviewModal
          booking={reviewing}
          onClose={() => setReviewing(null)}
          onSuccess={() => {
            setReviewing(null);
            setReviewed(true);
          }}
        />
      )}
    </div>
  );
}
