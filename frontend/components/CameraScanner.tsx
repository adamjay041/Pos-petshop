'use client';

import { useEffect, useRef, useState } from 'react';

// Scan barcode via kamera (BarcodeDetector API — Chrome/Edge).
// Barcode reader fisik tidak butuh komponen ini: ia mengetik kode + Enter
// seperti keyboard biasa, langsung ditangkap input scan di halaman kasir.

interface DetectedBarcode {
  rawValue: string;
}

interface BarcodeDetectorLike {
  detect(source: HTMLVideoElement): Promise<DetectedBarcode[]>;
}

declare global {
  interface Window {
    BarcodeDetector?: new (options?: { formats: string[] }) => BarcodeDetectorLike;
  }
}

export default function CameraScanner({
  onScan,
  onClose,
}: {
  onScan: (code: string) => void;
  onClose: () => void;
}) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    let stream: MediaStream | null = null;
    let timer: ReturnType<typeof setInterval> | null = null;
    let done = false;

    async function start() {
      if (!window.BarcodeDetector) {
        setError('Browser ini belum mendukung scan kamera (BarcodeDetector). Gunakan Chrome/Edge, atau pakai barcode reader fisik.');
        return;
      }
      try {
        stream = await navigator.mediaDevices.getUserMedia({
          video: { facingMode: 'environment' },
        });
      } catch {
        setError('Kamera tidak bisa diakses. Izinkan akses kamera di browser, lalu coba lagi.');
        return;
      }
      const video = videoRef.current;
      if (!video) return;
      video.srcObject = stream;
      await video.play();

      const detector = new window.BarcodeDetector({
        formats: ['code_128', 'ean_13', 'ean_8', 'qr_code', 'code_39'],
      });
      timer = setInterval(async () => {
        if (done || !videoRef.current || videoRef.current.readyState < 2) return;
        try {
          const codes = await detector.detect(videoRef.current);
          if (codes.length > 0 && codes[0].rawValue) {
            done = true;
            onScan(codes[0].rawValue);
          }
        } catch {
          // frame belum siap — abaikan, coba lagi di tick berikutnya
        }
      }, 200);
    }

    start();
    return () => {
      done = true;
      if (timer) clearInterval(timer);
      stream?.getTracks().forEach((t) => t.stop());
    };
  }, [onScan]);

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4" onClick={onClose}>
      <div className="w-full max-w-lg rounded-xl bg-white p-4 shadow-xl" onClick={(e) => e.stopPropagation()}>
        <div className="mb-3 flex items-center justify-between">
          <h2 className="font-semibold">📷 Scan Barcode via Kamera</h2>
          <button onClick={onClose} className="text-gray-400 hover:text-gray-600" aria-label="Tutup">✕</button>
        </div>
        {error ? (
          <p className="rounded bg-red-50 p-3 text-sm text-red-700">{error}</p>
        ) : (
          <>
            <video ref={videoRef} className="w-full rounded-lg bg-black" muted playsInline />
            <p className="mt-2 text-center text-sm text-gray-500">
              Arahkan kamera ke barcode kartu member atau produk…
            </p>
          </>
        )}
      </div>
    </div>
  );
}
