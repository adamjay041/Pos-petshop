'use client';

import { useCallback, useEffect, useState } from 'react';
import { useParams } from 'next/navigation';
import MemberCard from '@/components/MemberCard';
import Modal from '@/components/Modal';
import { api } from '@/lib/api';
import { formatDate, formatRupiah, speciesEmoji } from '@/lib/format';
import type { Customer, CustomerMembership, MembershipType, Pet, RewardStatus } from '@/lib/types';

const EMPTY_PET = {
  name: '', species: 'cat', breed: '', gender: '', color: '',
  birth_date: '', weight_kg: '', notes: '',
};

export default function CustomerDetailPage() {
  const { id } = useParams<{ id: string }>();
  const [customer, setCustomer] = useState<Customer | null>(null);
  const [pets, setPets] = useState<Pet[]>([]);
  const [reward, setReward] = useState<RewardStatus | null>(null);
  const [memberships, setMemberships] = useState<CustomerMembership[]>([]);
  const [types, setTypes] = useState<MembershipType[]>([]);

  const [petModal, setPetModal] = useState(false);
  const [editingPet, setEditingPet] = useState<Pet | null>(null);
  const [petForm, setPetForm] = useState(EMPTY_PET);
  const [sellModal, setSellModal] = useState(false);
  const [selectedType, setSelectedType] = useState('');
  const [cardPet, setCardPet] = useState<Pet | null>(null);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    const [c, p, r, m] = await Promise.all([
      api<Customer>(`/customers/${id}`),
      api<Pet[]>(`/customers/${id}/pets`),
      api<RewardStatus>(`/customers/${id}/grooming-reward`),
      api<CustomerMembership[]>(`/customers/${id}/memberships`),
    ]);
    setCustomer(c.data);
    setPets(p.data ?? []);
    setReward(r.data);
    setMemberships(m.data ?? []);
  }, [id]);

  useEffect(() => {
    load();
  }, [load]);

  function openCreatePet() {
    setEditingPet(null);
    setPetForm(EMPTY_PET);
    setError('');
    setPetModal(true);
  }

  function openEditPet(p: Pet) {
    setEditingPet(p);
    setPetForm({
      name: p.name, species: p.species, breed: p.breed, gender: p.gender, color: p.color,
      birth_date: p.birth_date ? p.birth_date.slice(0, 10) : '',
      weight_kg: p.weight_kg != null ? String(p.weight_kg) : '',
      notes: p.notes,
    });
    setError('');
    setPetModal(true);
  }

  async function savePet(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    const body = {
      name: petForm.name,
      species: petForm.species,
      breed: petForm.breed,
      gender: petForm.gender,
      color: petForm.color,
      birth_date: petForm.birth_date ? new Date(petForm.birth_date).toISOString() : null,
      weight_kg: petForm.weight_kg ? parseFloat(petForm.weight_kg) : null,
      notes: petForm.notes,
    };
    try {
      if (editingPet) {
        await api(`/pets/${editingPet.id}`, { method: 'PUT', body });
      } else {
        await api(`/customers/${id}/pets`, { method: 'POST', body });
      }
      setPetModal(false);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menyimpan');
    }
  }

  async function deletePet(petId: string) {
    if (!confirm('Hapus pet ini?')) return;
    await api(`/pets/${petId}`, { method: 'DELETE' });
    load();
  }

  async function sellMembership(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    try {
      await api(`/customers/${id}/memberships`, { method: 'POST', body: { membership_type_id: selectedType } });
      setSellModal(false);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal menjual membership');
    }
  }

  async function openSell() {
    setError('');
    const res = await api<MembershipType[]>('/membership-types', { params: { active: true } });
    setTypes(res.data ?? []);
    setSelectedType(res.data?.[0]?.id ?? '');
    setSellModal(true);
  }

  if (!customer) return <p className="text-gray-500">Memuat…</p>;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">{customer.name}</h1>
        <p className="text-sm text-gray-500">
          {customer.phone || 'tanpa telepon'} {customer.email && `· ${customer.email}`}
        </p>
      </div>

      {/* Punch card grooming */}
      {reward && reward.enabled && (
        <section className="card bg-brand-50">
          <h2 className="mb-2 font-semibold">🎁 Kartu Grooming ({reward.threshold}x gratis 1)</h2>
          <div className="mb-2 flex flex-wrap gap-1.5">
            {Array.from({ length: reward.threshold }).map((_, i) => (
              <span
                key={i}
                className={`flex h-8 w-8 items-center justify-center rounded-full text-sm ${
                  i < reward.progress ? 'bg-brand-600 text-white' : 'border border-gray-300 bg-white text-gray-400'
                }`}
              >
                {i < reward.progress ? '✂️' : i + 1}
              </span>
            ))}
          </div>
          <p className="text-sm text-gray-700">
            {reward.eligible ? (
              <span className="font-semibold text-brand-700">
                🎉 Berhak 1x grooming GRATIS! Pilih “Pakai reward” saat booking.
              </span>
            ) : (
              <>Progress: {reward.progress}/{reward.threshold} grooming. Total selesai: {reward.paid_done}, reward terpakai: {reward.rewards_used}.</>
            )}
          </p>
        </section>
      )}

      {/* Pets */}
      <section className="card">
        <div className="mb-3 flex items-center justify-between">
          <h2 className="font-semibold">🐾 Biodata Pet ({pets.length})</h2>
          <button className="btn-primary" onClick={openCreatePet}>+ Pet</button>
        </div>
        {pets.length === 0 ? (
          <p className="text-sm text-gray-500">Belum ada pet. Tambahkan biodata kucing/anjing di sini.</p>
        ) : (
          <div className="grid gap-4 md:grid-cols-2">
            {pets.map((p) => (
              <div key={p.id} className="rounded-lg border border-gray-200 p-4">
                <div className="flex items-start justify-between">
                  <div className="text-lg font-semibold">
                    {speciesEmoji(p.species)} {p.name}
                  </div>
                  <div className="flex gap-1">
                    <button className="text-sm text-gray-500 hover:text-brand-600" onClick={() => openEditPet(p)}>✏️</button>
                    <button className="text-sm text-gray-500 hover:text-red-600" onClick={() => deletePet(p.id)}>🗑️</button>
                  </div>
                </div>
                <dl className="mt-2 grid grid-cols-2 gap-x-4 gap-y-1 text-sm text-gray-600">
                  <dt>Jenis</dt><dd>{p.species}{p.breed && ` · ${p.breed}`}</dd>
                  <dt>Kelamin</dt><dd>{p.gender || '—'}</dd>
                  <dt>Warna</dt><dd>{p.color || '—'}</dd>
                  <dt>Lahir</dt><dd>{p.birth_date ? formatDate(p.birth_date) : '—'}</dd>
                  <dt>Berat</dt><dd>{p.weight_kg != null ? `${p.weight_kg} kg` : '—'}</dd>
                  <dt>No. Member</dt><dd className="font-mono">{p.member_code || '—'}</dd>
                </dl>
                {p.notes && <p className="mt-2 rounded bg-amber-50 p-2 text-xs text-amber-800">📝 {p.notes}</p>}
                {p.member_code && (
                  <button className="btn-secondary mt-3 w-full justify-center" onClick={() => setCardPet(p)}>
                    💳 Kartu Member
                  </button>
                )}
              </div>
            ))}
          </div>
        )}
      </section>

      {/* Memberships */}
      <section className="card">
        <div className="mb-3 flex items-center justify-between">
          <h2 className="font-semibold">🎫 Membership</h2>
          <button className="btn-primary" onClick={openSell}>+ Jual Membership</button>
        </div>
        {memberships.length === 0 ? (
          <p className="text-sm text-gray-500">Belum punya membership.</p>
        ) : (
          <ul className="space-y-2">
            {memberships.map((m) => (
              <li key={m.id} className="flex items-center justify-between rounded-lg border border-gray-200 p-3 text-sm">
                <div>
                  <div className="font-medium">
                    {m.type_name}
                    {m.discount_percent > 0 && <span className="badge ml-1 bg-green-100 text-green-800">💸 {m.discount_percent}%</span>}
                    {m.free_pickup && <span className="badge ml-1 bg-blue-100 text-blue-800">🚚 antar jemput</span>}
                  </div>
                  <div className="text-gray-500">
                    {m.total_sessions > 0 && `${m.service_name} · sisa ${m.remaining_sessions}/${m.total_sessions} sesi · `}
                    exp {formatDate(m.expires_at)} ({m.days_remaining} hari)
                  </div>
                </div>
                <span className={`badge ${m.status === 'active' ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'}`}>
                  {m.status}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>

      {/* Pet modal */}
      <Modal title={editingPet ? 'Edit Pet' : 'Pet Baru'} open={petModal} onClose={() => setPetModal(false)} wide>
        <form onSubmit={savePet} className="grid grid-cols-2 gap-4">
          <div>
            <label className="label">Nama *</label>
            <input className="input" value={petForm.name} onChange={(e) => setPetForm({ ...petForm, name: e.target.value })} required />
          </div>
          <div>
            <label className="label">Jenis *</label>
            <select className="input" value={petForm.species} onChange={(e) => setPetForm({ ...petForm, species: e.target.value })}>
              <option value="cat">Kucing</option>
              <option value="dog">Anjing</option>
              <option value="rabbit">Kelinci</option>
              <option value="other">Lainnya</option>
            </select>
          </div>
          <div>
            <label className="label">Ras / Breed</label>
            <input className="input" value={petForm.breed} onChange={(e) => setPetForm({ ...petForm, breed: e.target.value })} placeholder="Persia, Anggora…" />
          </div>
          <div>
            <label className="label">Kelamin</label>
            <select className="input" value={petForm.gender} onChange={(e) => setPetForm({ ...petForm, gender: e.target.value })}>
              <option value="">—</option>
              <option value="male">Jantan</option>
              <option value="female">Betina</option>
            </select>
          </div>
          <div>
            <label className="label">Warna</label>
            <input className="input" value={petForm.color} onChange={(e) => setPetForm({ ...petForm, color: e.target.value })} />
          </div>
          <div>
            <label className="label">Tanggal lahir</label>
            <input className="input" type="date" value={petForm.birth_date} onChange={(e) => setPetForm({ ...petForm, birth_date: e.target.value })} />
          </div>
          <div>
            <label className="label">Berat (kg)</label>
            <input className="input" type="number" step="0.1" min="0" value={petForm.weight_kg} onChange={(e) => setPetForm({ ...petForm, weight_kg: e.target.value })} />
          </div>
          <div className="col-span-2">
            <label className="label">Catatan (kondisi khusus, alergi, riwayat grooming)</label>
            <textarea className="input" rows={2} value={petForm.notes} onChange={(e) => setPetForm({ ...petForm, notes: e.target.value })} />
          </div>
          {error && <p className="col-span-2 text-sm text-red-600">{error}</p>}
          <div className="col-span-2 flex justify-end gap-2">
            <button type="button" className="btn-secondary" onClick={() => setPetModal(false)}>Batal</button>
            <button className="btn-primary">Simpan</button>
          </div>
        </form>
      </Modal>

      {/* Kartu member dengan barcode — bisa discan barcode reader / kamera di kasir */}
      <Modal title="💳 Kartu Member" open={!!cardPet} onClose={() => setCardPet(null)}>
        {cardPet && customer && <MemberCard pet={cardPet} owner={customer} />}
      </Modal>

      {/* Sell membership modal */}
      <Modal title="Jual Membership" open={sellModal} onClose={() => setSellModal(false)}>
        <form onSubmit={sellMembership} className="space-y-4">
          {types.length === 0 ? (
            <p className="text-sm text-gray-500">Belum ada paket membership aktif. Buat dulu di menu Membership.</p>
          ) : (
            <div className="space-y-2">
              {types.map((t) => (
                <label key={t.id} className={`flex cursor-pointer items-center justify-between rounded-lg border p-3 text-sm ${selectedType === t.id ? 'border-brand-600 bg-brand-50' : 'border-gray-200'}`}>
                  <span>
                    <input type="radio" className="mr-2" checked={selectedType === t.id} onChange={() => setSelectedType(t.id)} />
                    <span className="font-medium">{t.name}</span>
                    <span className="block pl-5 text-gray-500">
                      {t.service_name} · {t.total_sessions} sesi · {t.validity_days} hari
                    </span>
                  </span>
                  <span className="text-right">
                    <span className="font-semibold">{formatRupiah(t.price)}</span>
                    {t.savings > 0 && <span className="block text-xs text-brand-600">hemat {formatRupiah(t.savings)}</span>}
                  </span>
                </label>
              ))}
            </div>
          )}
          {error && <p className="text-sm text-red-600">{error}</p>}
          <div className="flex justify-end gap-2">
            <button type="button" className="btn-secondary" onClick={() => setSellModal(false)}>Batal</button>
            <button className="btn-primary" disabled={!selectedType}>Jual</button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
