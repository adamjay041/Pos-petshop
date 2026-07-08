'use client';

import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import { useEffect, useState } from 'react';
import { api, clearSession, currentUser } from '@/lib/api';
import { syncPendingSales } from '@/lib/offline';
import type { User } from '@/lib/types';

// roles: siapa yang melihat menu ini — tanpa roles = semua.
// Pembatasan sesungguhnya tetap di backend (RequireRole).
const NAV: { href: string; label: string; icon: string; roles?: string[] }[] = [
  { href: '/dashboard', label: 'Dashboard', icon: '📊' },
  { href: '/kasir', label: 'Kasir', icon: '🛒' },
  { href: '/sales', label: 'Riwayat Transaksi', icon: '🧾' },
  { href: '/appointments', label: 'Appointment', icon: '📅' },
  { href: '/customers', label: 'Customer & Pet', icon: '🐾' },
  { href: '/inventory', label: 'Inventory', icon: '📦' },
  { href: '/membership', label: 'Membership', icon: '🎫' },
  { href: '/promo', label: 'Promo & Diskon', icon: '🏷️' },
  { href: '/services', label: 'Layanan', icon: '✂️' },
  { href: '/karyawan', label: 'Karyawan', icon: '👥', roles: ['owner'] },
  { href: '/settings', label: 'Pengaturan', icon: '⚙️', roles: ['owner'] },
];

export default function Shell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const [user, setUser] = useState<User | null>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [offline, setOffline] = useState(false);

  // Indikator jaringan — kasir perlu tahu kondisi koneksi sebelum checkout.
  // Saat koneksi kembali, antrian transaksi offline dikirim otomatis (idempotent
  // via client_ref, jadi aman walau halaman kasir juga memicu sync yang sama).
  useEffect(() => {
    setOffline(!navigator.onLine);
    syncPendingSales().catch(() => {});
    const on = () => {
      setOffline(false);
      syncPendingSales().catch(() => {});
    };
    const off = () => setOffline(true);
    window.addEventListener('online', on);
    window.addEventListener('offline', off);
    return () => {
      window.removeEventListener('online', on);
      window.removeEventListener('offline', off);
    };
  }, []);

  useEffect(() => {
    const token = localStorage.getItem('access_token');
    if (!token) {
      router.replace('/login');
      return;
    }
    const u = currentUser();
    if (u) {
      setUser(u);
      return;
    }
    // localStorage 'user' hilang (mis. dibersihkan) — ambil ulang dari /auth/me
    api<User>('/auth/me')
      .then((res) => {
        localStorage.setItem('user', JSON.stringify(res.data));
        setUser(res.data);
      })
      .catch(() => {
        // token tidak valid — biarkan interceptor 401 yang mengarahkan ke login
      });
  }, [router]);

  // Tutup drawer setiap pindah halaman (mobile)
  useEffect(() => {
    setDrawerOpen(false);
  }, [pathname]);

  async function logout() {
    try {
      await api('/auth/logout', { method: 'POST' });
    } catch {
      // abaikan — sesi tetap dihapus di client
    }
    clearSession();
    router.replace('/login');
  }

  const nav = NAV.filter((item) => !item.roles || (user && item.roles.includes(user.role)));

  return (
    <div className="flex min-h-screen">
      {/* Topbar — hanya mobile */}
      <header className="fixed inset-x-0 top-0 z-40 flex h-14 items-center gap-3 border-b border-gray-200 bg-white px-4 lg:hidden">
        <button
          className="rounded-lg border border-gray-200 px-3 py-1.5 text-lg"
          onClick={() => setDrawerOpen(true)}
          aria-label="Buka menu"
        >
          ☰
        </button>
        <span className="text-lg font-bold text-brand-700">🐕 Petshop POS</span>
      </header>

      {/* Overlay drawer mobile */}
      {drawerOpen && (
        <div className="fixed inset-0 z-40 bg-black/40 lg:hidden" onClick={() => setDrawerOpen(false)} />
      )}

      {/* Sidebar: drawer di mobile, tetap di desktop */}
      <aside
        className={`fixed inset-y-0 left-0 z-50 flex w-60 flex-col border-r border-gray-200 bg-white transition-transform duration-200 lg:translate-x-0 ${
          drawerOpen ? 'translate-x-0' : '-translate-x-full'
        }`}
      >
        <div className="flex items-center justify-between px-5 py-5">
          <div className="flex items-center gap-2">
            <span className="text-2xl">🐕</span>
            <span className="text-lg font-bold text-brand-700">Petshop POS</span>
          </div>
          <button className="text-gray-400 lg:hidden" onClick={() => setDrawerOpen(false)} aria-label="Tutup menu">
            ✕
          </button>
        </div>
        <nav className="flex-1 space-y-1 overflow-y-auto px-3">
          {nav.map((item) => (
            <Link
              key={item.href}
              href={item.href}
              className={`flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium ${
                pathname.startsWith(item.href)
                  ? 'bg-brand-50 text-brand-700'
                  : 'text-gray-600 hover:bg-gray-50'
              }`}
            >
              <span>{item.icon}</span> {item.label}
            </Link>
          ))}
        </nav>
        <div className="border-t border-gray-200 p-4">
          <div className="mb-2 text-sm">
            <div className="font-medium">{user?.name ?? '—'}</div>
            <div className="text-xs text-gray-500">{user?.role}</div>
          </div>
          <button onClick={logout} className="btn-secondary w-full justify-center">
            Keluar
          </button>
        </div>
      </aside>

      <main className="min-w-0 flex-1 p-4 pt-[4.5rem] md:p-6 md:pt-[4.5rem] lg:ml-60 lg:p-8 lg:pt-8">
        {children}
      </main>

      {/* Banner offline */}
      {offline && (
        <div className="fixed inset-x-0 bottom-0 z-50 bg-amber-500 py-1.5 text-center text-sm font-medium text-white">
          📡 Offline — data terakhir ditampilkan, transaksi butuh koneksi
        </div>
      )}
    </div>
  );
}
