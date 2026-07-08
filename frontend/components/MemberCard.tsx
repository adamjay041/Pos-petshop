'use client';

import { barcodeSvg } from '@/lib/barcode';
import { formatDate, speciesEmoji } from '@/lib/format';
import type { Customer, Pet } from '@/lib/types';

// Kartu member pet (rasio kartu ATM 85.6×54mm) dengan barcode Code 128
// yang bisa discan pakai barcode reader fisik maupun kamera.

function cardHtml(pet: Pet, owner: Customer): string {
  const barcode = barcodeSvg(pet.member_code, { height: 44, moduleWidth: 2, showText: true });
  return `
  <div class="member-card">
    <div class="mc-head">
      <span class="mc-brand">🐾 Petshop</span>
      <span class="mc-type">MEMBER CARD</span>
    </div>
    <div class="mc-body">
      <div class="mc-pet">${speciesEmoji(pet.species)} <strong>${pet.name}</strong>${pet.breed ? ` · ${pet.breed}` : ''}</div>
      <div class="mc-meta">
        ${pet.gender === 'male' ? 'Jantan' : pet.gender === 'female' ? 'Betina' : ''}
        ${pet.color ? ` · ${pet.color}` : ''}
        ${pet.birth_date ? ` · lahir ${formatDate(pet.birth_date)}` : ''}
      </div>
      <div class="mc-owner">Pemilik: ${owner.name}${owner.phone ? ` · ${owner.phone}` : ''}</div>
    </div>
    <div class="mc-barcode">${barcode}</div>
  </div>`;
}

const CARD_CSS = `
  .member-card {
    width: 340px; border-radius: 14px; overflow: hidden;
    border: 1px solid #d1d5db; background: #fff; color: #111827;
    font-family: ui-sans-serif, system-ui, sans-serif;
    box-shadow: 0 2px 8px rgba(0,0,0,.08);
  }
  .mc-head {
    display: flex; justify-content: space-between; align-items: center;
    padding: 10px 14px; color: #fff;
    background: linear-gradient(135deg, #0d9488, #115e59);
  }
  .mc-brand { font-weight: 700; font-size: 15px; }
  .mc-type { font-size: 10px; letter-spacing: 2px; opacity: .9; }
  .mc-body { padding: 10px 14px 4px; }
  .mc-pet { font-size: 16px; }
  .mc-meta, .mc-owner { font-size: 11px; color: #4b5563; margin-top: 2px; }
  .mc-barcode { display: flex; justify-content: center; padding: 6px 10px 10px; }
  .mc-barcode svg { max-width: 100%; height: auto; }
`;

// Cetak kartu lewat window baru — hanya kartu yang tercetak, bukan seluruh halaman.
export function printMemberCard(pet: Pet, owner: Customer) {
  const win = window.open('', '_blank', 'width=480,height=360');
  if (!win) return;
  win.document.write(`<!doctype html><html><head><title>Kartu Member — ${pet.name}</title>
    <style>${CARD_CSS} body { margin: 16px; display: flex; justify-content: center; }
    @media print { body { margin: 0; } .member-card { box-shadow: none; } }</style>
    </head><body>${cardHtml(pet, owner)}</body></html>`);
  win.document.close();
  win.focus();
  win.print();
}

export default function MemberCard({ pet, owner }: { pet: Pet; owner: Customer }) {
  return (
    <div className="flex flex-col items-center gap-3">
      <style>{CARD_CSS}</style>
      <div dangerouslySetInnerHTML={{ __html: cardHtml(pet, owner) }} />
      <button className="btn-primary" onClick={() => printMemberCard(pet, owner)}>
        🖨️ Cetak Kartu
      </button>
    </div>
  );
}
