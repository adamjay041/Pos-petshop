/// <reference lib="webworker" />
// Service worker Petshop POS (Serwist).
// Strategi: precache app shell + cache katalog API (GET) supaya kasir tetap
// bisa melihat produk/layanan/customer saat internet putus.
// Yang TIDAK PERNAH di-cache: mutasi (POST/PUT/DELETE), /auth/*, /sales.

import type { PrecacheEntry, SerwistGlobalConfig } from 'serwist';
import { defaultCache } from '@serwist/next/worker';
import { ExpirationPlugin, Serwist, StaleWhileRevalidate } from 'serwist';

declare global {
  interface WorkerGlobalScope extends SerwistGlobalConfig {
    __SW_MANIFEST: (PrecacheEntry | string)[] | undefined;
  }
}

declare const self: ServiceWorkerGlobalScope;

const serwist = new Serwist({
  precacheEntries: self.__SW_MANIFEST,
  skipWaiting: true,
  clientsClaim: true,
  navigationPreload: true,
  runtimeCaching: [
    {
      // Katalog API — data terakhir tampil dulu, revalidasi di belakang layar.
      matcher: ({ request, url }) =>
        request.method === 'GET' &&
        url.pathname.startsWith('/api/v1/') &&
        !url.pathname.startsWith('/api/v1/auth') &&
        !url.pathname.startsWith('/api/v1/sales'),
      handler: new StaleWhileRevalidate({
        cacheName: 'api-catalog',
        plugins: [
          new ExpirationPlugin({ maxEntries: 200, maxAgeSeconds: 24 * 60 * 60 }),
        ],
      }),
    },
    ...defaultCache,
  ],
  fallbacks: {
    entries: [
      {
        // Navigasi ke halaman yang belum ter-cache saat offline → halaman fallback.
        url: '/~offline',
        matcher: ({ request }) => request.destination === 'document',
      },
    ],
  },
});

serwist.addEventListeners();
