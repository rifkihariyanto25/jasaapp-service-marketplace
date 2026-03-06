import { useState, useEffect } from "react";
import { Link } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { getMyBookings, updateBookingStatus } from "../api/bookings";
import { getMyPayments, createPayment } from "../api/payments";
import { createReview } from "../api/reviews";
import { formatRupiah, formatDate, statusColor } from "../utils/helpers";

const TABS = ["Booking Saya", "Pembayaran", "Jasa Saya"];

export default function Dashboard() {
  const { user } = useAuth();
  const [tab, setTab] = useState(0);
  const [bookings, setBookings] = useState([]);
  const [payments, setPayments] = useState([]);
  const [loading, setLoading] = useState(true);

  const loadData = async () => {
    setLoading(true);
    try {
      const [bRes, pRes] = await Promise.all([
        getMyBookings(),
        getMyPayments(),
      ]);
      setBookings(bRes.data.data || []);
      setPayments(pRes.data.data || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const handleCancelBooking = async (id) => {
    if (!confirm("Batalkan booking ini?")) return;
    try {
      await updateBookingStatus(id, "cancelled");
      setBookings((prev) =>
        prev.map((b) => (b.id === id ? { ...b, status: "cancelled" } : b)),
      );
    } catch (err) {
      alert(err.response?.data?.message || "Gagal membatalkan");
    }
  };

  const handlePayment = async (bookingId, amount) => {
    try {
      await createPayment({
        booking_id: bookingId,
        amount: Number(amount),
        payment_method: "transfer bank",
      });
      await loadData();
      alert("Pembayaran berhasil dibuat!");
    } catch (err) {
      alert(err.response?.data?.message || "Gagal membuat pembayaran");
    }
  };

  const handleReview = async (booking) => {
    const ratingStr = prompt("Rating (1-5):", "5");
    const rating = Number(ratingStr);
    if (!ratingStr || rating < 1 || rating > 5) return;
    const comment = prompt("Komentar:") || "";
    try {
      await createReview({ service_id: booking.service_id, rating, comment });
      alert("Review berhasil dikirim!");
    } catch (err) {
      alert(err.response?.data?.message || "Gagal mengirim review");
    }
  };

  const paidBookingIds = new Set(payments.map((p) => p.booking_id));
  const visibleTabs = user?.role === "provider" ? TABS : TABS.slice(0, 2);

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
            {user?.role}
          </span>
        </p>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
        {[
          {
            label: "Total Booking",
            value: bookings.length,
            color: "text-blue-600",
          },
          {
            label: "Pending",
            value: bookings.filter((b) => b.status === "pending").length,
            color: "text-yellow-600",
          },
          {
            label: "Selesai",
            value: bookings.filter((b) => b.status === "completed").length,
            color: "text-green-600",
          },
          {
            label: "Pembayaran",
            value: payments.length,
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
      <div className="flex gap-1 bg-gray-100 rounded-xl p-1 mb-6 w-fit">
        {visibleTabs.map((t, i) => (
          <button
            key={t}
            onClick={() => setTab(i)}
            className={`px-5 py-2 rounded-lg text-sm font-medium transition-all ${
              tab === i
                ? "bg-white shadow text-blue-600"
                : "text-gray-500 hover:text-gray-700"
            }`}
          >
            {t}
          </button>
        ))}
      </div>

      {loading ? (
        <div className="text-center py-12 text-gray-400">Memuat data...</div>
      ) : (
        <>
          {/* Tab Bookings */}
          {tab === 0 && (
            <div className="space-y-4">
              {bookings.length === 0 ? (
                <div className="text-center py-16 text-gray-400">
                  <div className="text-4xl mb-3">📋</div>
                  <p>
                    Belum ada booking.{" "}
                    <Link to="/" className="text-blue-600 hover:underline">
                      Cari jasa
                    </Link>
                  </p>
                </div>
              ) : (
                bookings.map((b) => (
                  <div key={b.id} className="card">
                    <div className="flex items-start justify-between">
                      <div className="flex-1">
                        <div className="flex items-center gap-2 mb-1">
                          <h3 className="font-semibold text-gray-800">
                            {b.service?.name || "Jasa #" + b.service_id}
                          </h3>
                          <span className={`badge ${statusColor(b.status)}`}>
                            {b.status}
                          </span>
                        </div>
                        <p className="text-sm text-gray-500">
                          📅 {formatDate(b.booking_date)} · ⏰ {b.booking_time}{" "}
                          · ⏱ {b.duration} menit
                        </p>
                        {b.service?.price && (
                          <p className="text-sm font-medium text-blue-600 mt-1">
                            {formatRupiah(b.service.price)}
                          </p>
                        )}
                      </div>
                      <div className="flex flex-col gap-2 ml-4">
                        {b.status === "pending" && (
                          <button
                            onClick={() => handleCancelBooking(b.id)}
                            className="btn-danger text-xs py-1.5 px-3"
                          >
                            Batalkan
                          </button>
                        )}
                        {b.status === "pending" &&
                          !paidBookingIds.has(b.id) && (
                            <button
                              onClick={() =>
                                handlePayment(b.id, b.service?.price || 0)
                              }
                              className="btn-primary text-xs py-1.5 px-3"
                            >
                              Bayar
                            </button>
                          )}
                        {b.status === "completed" && (
                          <button
                            onClick={() => handleReview(b)}
                            className="btn-secondary text-xs py-1.5 px-3"
                          >
                            Review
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
                <div className="text-center py-16 text-gray-400">
                  <div className="text-4xl mb-3">💳</div>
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
                        {p.payment_method} · {formatDate(p.created_at)}
                      </p>
                    </div>
                    <div className="text-right">
                      <p className="font-bold text-gray-900">
                        {formatRupiah(p.amount)}
                      </p>
                      <span className={`badge ${statusColor(p.status)}`}>
                        {p.status}
                      </span>
                    </div>
                  </div>
                ))
              )}
            </div>
          )}

          {/* Tab Provider Services */}
          {tab === 2 && user?.role === "provider" && (
            <div>
              <div className="flex justify-between items-center mb-4">
                <h2 className="font-semibold text-gray-800">Jasa Saya</h2>
                <Link
                  to="/services/create"
                  className="btn-primary text-sm py-1.5"
                >
                  + Tambah Jasa
                </Link>
              </div>
              <div className="text-center py-16 text-gray-400">
                <div className="text-4xl mb-3">🔧</div>
                <p>
                  Kelola jasa dari halaman utama atau{" "}
                  <Link
                    to="/services/create"
                    className="text-blue-600 hover:underline"
                  >
                    tambah jasa baru
                  </Link>
                </p>
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}
