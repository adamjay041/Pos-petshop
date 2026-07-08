// Halaman fallback saat offline dan halaman tujuan belum ada di cache.
export const metadata = { title: 'Offline — Petshop POS' };

export default function OfflinePage() {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center gap-3 p-6 text-center">
      <div className="text-5xl">📡</div>
      <h1 className="text-xl font-bold">Tidak ada koneksi internet</h1>
      <p className="max-w-sm text-sm text-gray-500">
        Halaman ini belum tersimpan untuk mode offline. Periksa koneksi lalu coba lagi —
        halaman yang pernah dibuka tetap bisa diakses tanpa internet.
      </p>
      <a href="/kasir" className="btn-primary mt-2">
        ← Kembali ke Kasir
      </a>
    </div>
  );
}
