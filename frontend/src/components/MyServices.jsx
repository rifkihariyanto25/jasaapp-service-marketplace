import { useState, useEffect } from "react";
import { Link } from "react-router-dom";
import { getMyServices, deleteService } from "../api/services";
import { formatRupiah } from "../utils/helpers";

export default function MyServices() {
  const [services, setServices] = useState(null);
  const [error, setError] = useState("");

  useEffect(() => {
    getMyServices()
      .then((res) => setServices(res.data.data || []))
      .catch(() => setError("Gagal memuat jasa. Coba muat ulang halaman."));
  }, []);

  const handleDelete = async (service) => {
    if (!confirm(`Hapus jasa "${service.name}"?`)) return;
    try {
      await deleteService(service.id);
      setServices((prev) => prev.filter((s) => s.id !== service.id));
    } catch (err) {
      alert(err.response?.data?.message || "Gagal menghapus jasa");
    }
  };

  return (
    <div>
      <div className="flex justify-between items-center mb-4">
        <h2 className="font-semibold text-gray-800">Jasa Saya</h2>
        <Link to="/services/create" className="btn-primary text-sm py-1.5">
          + Tambah Jasa
        </Link>
      </div>
      {error ? (
        <div className="text-center py-12 text-red-600">{error}</div>
      ) : !services ? (
        <div className="text-center py-12 text-gray-500">Memuat jasa...</div>
      ) : services.length === 0 ? (
        <div className="text-center py-16 text-gray-500">
          Belum ada jasa. Tambahkan jasa pertamamu.
        </div>
      ) : (
        <div className="space-y-4">
          {services.map((s) => (
            <div key={s.id} className="card">
              <Link
                to={`/services/${s.id}`}
                className="font-semibold text-gray-800 hover:text-blue-600"
              >
                {s.name}
              </Link>
              <p className="text-sm text-gray-500 mt-1">
                {formatRupiah(s.price)}, {s.duration} menit
              </p>
              <div className="flex gap-2 mt-4">
                <Link
                  to={`/services/${s.id}/edit`}
                  className="btn-secondary text-sm"
                >
                  Edit
                </Link>
                <button
                  onClick={() => handleDelete(s)}
                  className="btn-danger text-sm"
                >
                  Hapus
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
