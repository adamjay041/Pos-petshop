// Antrian transaksi offline (PWA Fase C).
// Checkout saat internet putus disimpan di IndexedDB, lalu dikirim ulang ke
// POST /sales saat online. Backend idempotent lewat client_ref — retry yang
// sama tidak akan tercatat dobel / memotong stok dua kali.

import { api, ApiError } from './api';
import type { Sale } from './types';

export interface PendingSale {
  client_ref: string;
  body: Record<string, unknown>; // payload persis untuk POST /sales
  display: Sale;                 // perkiraan client-side untuk struk & daftar antrian
  created_at: string;
  status: 'pending' | 'failed';  // failed = ditolak server (mis. stok habis), butuh keputusan kasir
  error?: string;
}

const DB_NAME = 'petshop-pos';
const STORE = 'pending_sales';

function openDb(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, 1);
    req.onupgradeneeded = () => {
      if (!req.result.objectStoreNames.contains(STORE)) {
        req.result.createObjectStore(STORE, { keyPath: 'client_ref' });
      }
    };
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}

function tx<T>(mode: IDBTransactionMode, fn: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  return openDb().then(
    (db) =>
      new Promise<T>((resolve, reject) => {
        const t = db.transaction(STORE, mode);
        const r = fn(t.objectStore(STORE));
        r.onsuccess = () => resolve(r.result);
        r.onerror = () => reject(r.error);
      })
  );
}

// Ref unik per transaksi — dipakai sebagai idempotency key & nomor struk sementara.
export function newClientRef(): string {
  return `OFF-${Date.now()}-${Math.random().toString(36).slice(2, 8).toUpperCase()}`;
}

export async function queueSale(p: PendingSale): Promise<void> {
  await tx('readwrite', (s) => s.put(p));
}

export async function listPendingSales(): Promise<PendingSale[]> {
  return (await tx('readonly', (s) => s.getAll() as IDBRequest<PendingSale[]>)) ?? [];
}

export async function removePendingSale(clientRef: string): Promise<void> {
  await tx('readwrite', (s) => s.delete(clientRef));
}

export async function countPendingSales(): Promise<number> {
  try {
    return await tx('readonly', (s) => s.count());
  } catch {
    return 0;
  }
}

export interface SyncResult {
  synced: number;
  failed: number;
  remaining: number;
}

let syncing = false;

// Kirim ulang semua transaksi pending. Aman dipanggil berulang/paralel (guard in-flight).
// - Sukses → hapus dari antrian.
// - Ditolak server 4xx (mis. stok habis) → tandai failed + simpan alasan, kasir memutuskan.
// - Gagal jaringan / 5xx → berhenti, coba lagi di kesempatan berikutnya.
export async function syncPendingSales(): Promise<SyncResult> {
  if (syncing || (typeof navigator !== 'undefined' && !navigator.onLine)) {
    return { synced: 0, failed: 0, remaining: await countPendingSales() };
  }
  syncing = true;
  let synced = 0;
  let failed = 0;
  try {
    const all = await listPendingSales();
    for (const p of all.filter((x) => x.status === 'pending')) {
      try {
        await api<Sale>('/sales', { method: 'POST', body: p.body });
        await removePendingSale(p.client_ref);
        synced++;
      } catch (err) {
        // 401 = sesi kedaluwarsa (masalah auth, bukan transaksinya) → coba lagi setelah login
        if (err instanceof ApiError && err.status >= 400 && err.status < 500 && err.status !== 401) {
          p.status = 'failed';
          p.error = err.message;
          await queueSale(p);
          failed++;
        } else {
          break; // masih offline / server error / 401 — jangan tandai gagal, coba lagi nanti
        }
      }
    }
  } finally {
    syncing = false;
  }
  return { synced, failed, remaining: await countPendingSales() };
}
