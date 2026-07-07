'use client';

import { useCallback, useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import Modal from '@/components/Modal';
import { api, currentUser } from '@/lib/api';
import { formatDate } from '@/lib/format';
import type { User } from '@/lib/types';

const ROLE_LABEL: Record<string, string> = { owner: 'Owner', cashier: 'Kasir', groomer: 'Groomer' };
const ROLE_COLOR: Record<string, string> = {
  owner: 'bg-purple-100 text-purple-800',
  cashier: 'bg-blue-100 text-blue-800',
  groomer: 'bg-amber-100 text-amber-800',
};

const EMPTY_FORM = { name: '', email: '', password: '', role: 'cashier' };

export default function KaryawanPage() {
  const router = useRouter();
  const [users, setUsers] = useState<User[]>([]);
  const [modal, setModal] = useState(false);
  const [editing, setEditing] = useState<User | null>(null);
  const [form, setForm] = useState(EMPTY_FORM);
  const [resetUser, setResetUser] = useState<User | null>(null);
  const [newPassword, setNewPassword] = useState('');
  const [error, setError] = useState('');

  const me = currentUser() as User | null;

  const load = useCallback(async () => {
    const res = await api<User[]>('/users');
    setUsers(res.data ?? []);
  }, []);

  useEffect(() => {
    // Guard UI — backend tetap menolak non-owner dengan 403
    (async () => {
      let u = currentUser() as User | null;
      if (!u) {
        try {
          u = (await api<User>('/auth/me')).data;
          localStorage.setItem('user', JSON.stringify(u));
        } catch {
          return; // 401 ditangani interceptor
        }
      }
      if (u.role !== 'owner') {
        router.replace('/dashboard');
        return;
      }
      load();
    })();
  }, [load, router]);

  function openCreate() {
    setEditing(null);
    setForm(EMPTY_FORM);
    setError('');
    setModal(true);
  }

  function openEdit(u: User) {
    setEditing(u);
    setForm({ name: u.name, email: u.email, password: '', role: u.role });
    setError('');
    setModal(true);
  }

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    try {
      if (editing) {
        await api(`/users/${editing.id}`, {
          method: 'PUT',
          body: { name: form.name, role: form.role, is_active: editing.is_active },
        });
      } else {
        await api('/users', { method: 'POST', body: form });
      }
      setModal(false);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menyimpan');
    }
  }

  async function toggleActive(u: User) {
    const action = u.is_active ? 'Nonaktifkan' : 'Aktifkan kembali';
    if (!confirm(`${action} ${u.name}? ${u.is_active ? 'Semua sesi login-nya akan diputus.' : ''}`)) return;
    try {
      await api(`/users/${u.id}`, {
        method: 'PUT',
        body: { name: u.name, role: u.role, is_active: !u.is_active },
      });
      load();
    } catch (err) {
      alert(err instanceof Error ? err.message : 'Gagal mengubah status');
    }
  }

  async function resetPassword(e: React.FormEvent) {
    e.preventDefault();
    if (!resetUser) return;
    setError('');
    try {
      await api(`/users/${resetUser.id}/password`, { method: 'PATCH', body: { password: newPassword } });
      setResetUser(null);
      setNewPassword('');
      alert('Password berhasil direset. Sesi lama karyawan diputus.');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal reset password');
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">👥 Karyawan</h1>
        <button className="btn-primary" onClick={openCreate}>+ Karyawan</button>
      </div>

      <div className="card overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b text-left text-gray-500">
              <th className="py-2">Nama</th>
              <th>Email</th>
              <th>Role</th>
              <th>Status</th>
              <th>Bergabung</th>
              <th className="text-right">Aksi</th>
            </tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr key={u.id} className={`border-b last:border-0 ${!u.is_active ? 'opacity-50' : ''}`}>
                <td className="py-2 font-medium">
                  {u.name} {u.id === me?.id && <span className="text-xs text-gray-400">(Anda)</span>}
                </td>
                <td>{u.email}</td>
                <td><span className={`badge ${ROLE_COLOR[u.role] ?? 'bg-gray-100'}`}>{ROLE_LABEL[u.role] ?? u.role}</span></td>
                <td>
                  <span className={`badge ${u.is_active ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'}`}>
                    {u.is_active ? 'Aktif' : 'Nonaktif'}
                  </span>
                </td>
                <td>{formatDate(u.created_at)}</td>
                <td className="text-right">
                  <div className="flex justify-end gap-2">
                    <button className="text-gray-500 hover:text-brand-600" title="Edit" onClick={() => openEdit(u)}>✏️</button>
                    <button className="text-gray-500 hover:text-brand-600" title="Reset password" onClick={() => { setResetUser(u); setNewPassword(''); setError(''); }}>🔑</button>
                    {u.id !== me?.id && (
                      <button
                        className={`text-gray-500 ${u.is_active ? 'hover:text-red-600' : 'hover:text-green-600'}`}
                        title={u.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                        onClick={() => toggleActive(u)}
                      >
                        {u.is_active ? '🚫' : '✅'}
                      </button>
                    )}
                  </div>
                </td>
              </tr>
            ))}
            {users.length === 0 && (
              <tr><td colSpan={6} className="py-6 text-center text-gray-500">Memuat…</td></tr>
            )}
          </tbody>
        </table>
      </div>

      <p className="text-xs text-gray-500">
        Owner: akses penuh (kelola karyawan, layanan, promo, membership, pengaturan). Kasir/Groomer: operasional —
        kasir, transaksi, customer & pet, appointment, stok. Menu yang dibatasi otomatis disembunyikan.
      </p>

      {/* Tambah / edit */}
      <Modal title={editing ? `Edit ${editing.name}` : 'Karyawan Baru'} open={modal} onClose={() => setModal(false)}>
        <form onSubmit={save} className="space-y-4">
          <div>
            <label className="label">Nama *</label>
            <input className="input" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
          </div>
          {!editing && (
            <>
              <div>
                <label className="label">Email *</label>
                <input className="input" type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} required />
              </div>
              <div>
                <label className="label">Password * (min 6 karakter)</label>
                <input className="input" type="password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} minLength={6} required />
              </div>
            </>
          )}
          <div>
            <label className="label">Role *</label>
            <select
              className="input"
              value={form.role}
              onChange={(e) => setForm({ ...form, role: e.target.value })}
              disabled={editing?.id === me?.id}
            >
              <option value="cashier">Kasir — transaksi & operasional</option>
              <option value="groomer">Groomer — jadwal grooming</option>
              <option value="owner">Owner — akses penuh</option>
            </select>
          </div>
          {error && <p className="text-sm text-red-600">{error}</p>}
          <div className="flex justify-end gap-2">
            <button type="button" className="btn-secondary" onClick={() => setModal(false)}>Batal</button>
            <button className="btn-primary">Simpan</button>
          </div>
        </form>
      </Modal>

      {/* Reset password */}
      <Modal title={`🔑 Reset Password — ${resetUser?.name ?? ''}`} open={!!resetUser} onClose={() => setResetUser(null)}>
        <form onSubmit={resetPassword} className="space-y-4">
          <div>
            <label className="label">Password baru * (min 6 karakter)</label>
            <input className="input" type="password" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} minLength={6} required autoFocus />
          </div>
          <p className="text-xs text-gray-500">Semua sesi login karyawan ini akan diputus setelah reset.</p>
          {error && <p className="text-sm text-red-600">{error}</p>}
          <div className="flex justify-end gap-2">
            <button type="button" className="btn-secondary" onClick={() => setResetUser(null)}>Batal</button>
            <button className="btn-primary">Reset</button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
