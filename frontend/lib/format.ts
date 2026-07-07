export const formatRupiah = (amount: number) =>
  new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', minimumFractionDigits: 0 }).format(amount);

export const formatDate = (iso: string) =>
  new Date(iso).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' });

export const formatDateTime = (iso: string) =>
  new Date(iso).toLocaleString('id-ID', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });

export const formatTime = (iso: string) =>
  new Date(iso).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });

export const speciesEmoji = (species: string) => {
  const s = species.toLowerCase();
  if (s.includes('cat') || s.includes('kucing')) return '🐈';
  if (s.includes('dog') || s.includes('anjing')) return '🐕';
  if (s.includes('rabbit') || s.includes('kelinci')) return '🐇';
  return '🐾';
};

export const STATUS_LABEL: Record<string, string> = {
  pending: 'Pending',
  confirmed: 'Dikonfirmasi',
  in_progress: 'Berlangsung',
  done: 'Selesai',
  cancelled: 'Batal',
};

export const STATUS_COLOR: Record<string, string> = {
  pending: 'bg-yellow-100 text-yellow-800',
  confirmed: 'bg-green-100 text-green-800',
  in_progress: 'bg-blue-100 text-blue-800',
  done: 'bg-emerald-100 text-emerald-800',
  cancelled: 'bg-red-100 text-red-700 line-through',
};
