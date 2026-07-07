// Code 128 (subset B) encoder — untuk barcode kartu member & struk.
// Tanpa dependensi eksternal; output SVG string sehingga bisa dipakai di
// komponen React (dangerouslySetInnerHTML) maupun window cetak.

// Tabel lebar modul standar Code 128, nilai 0–105 (6 elemen bar/spasi per simbol).
const WIDTHS = [
  '212222', '222122', '222221', '121223', '121322', '131222', '122213', '122312', '132212', '221213',
  '221312', '231212', '112232', '122132', '122231', '113222', '123122', '123221', '223211', '221132',
  '221231', '213212', '223112', '312131', '311222', '321122', '321221', '312212', '322112', '322211',
  '212123', '212321', '232121', '111323', '131123', '131321', '112313', '132113', '132311', '211313',
  '231113', '231311', '112133', '112331', '132131', '113123', '113321', '133121', '313121', '211331',
  '231131', '213113', '213311', '213131', '311123', '311321', '331121', '312113', '312311', '332111',
  '314111', '221411', '431111', '111224', '111422', '121124', '121421', '141122', '141221', '112214',
  '112412', '122114', '122411', '142112', '142211', '241211', '221114', '413111', '241112', '134111',
  '111242', '121142', '121241', '114212', '124112', '124211', '411212', '421112', '421211', '212141',
  '214121', '412121', '111143', '111341', '131141', '114113', '114311', '411113', '411311', '113141',
  '114131', '311141', '411131', '211412', '211214', '211232',
];
const STOP = '2331112';
const START_B = 104;

// encode128B mengembalikan urutan lebar elemen (bar, spasi, bar, …) diawali bar.
function encode128B(value: string): number[] {
  const values: number[] = [];
  for (const ch of value) {
    const code = ch.charCodeAt(0);
    if (code < 32 || code > 126) throw new Error(`Karakter tidak didukung Code 128B: ${ch}`);
    values.push(code - 32);
  }
  let checksum = START_B;
  values.forEach((v, i) => (checksum += v * (i + 1)));
  checksum %= 103;

  const symbols = [START_B, ...values, checksum];
  const widths: number[] = [];
  for (const s of symbols) for (const w of WIDTHS[s]) widths.push(Number(w));
  for (const w of STOP) widths.push(Number(w));
  return widths;
}

export interface BarcodeOptions {
  height?: number;      // tinggi bar (px)
  moduleWidth?: number; // lebar 1 modul (px)
  showText?: boolean;   // tampilkan kode di bawah barcode
  quietZone?: number;   // margin kiri/kanan dalam modul
}

// barcodeSvg menghasilkan SVG string barcode Code 128 untuk `value`.
export function barcodeSvg(value: string, opts: BarcodeOptions = {}): string {
  const { height = 56, moduleWidth = 2, showText = true, quietZone = 10 } = opts;
  const widths = encode128B(value);
  const totalModules = widths.reduce((a, b) => a + b, 0) + quietZone * 2;
  const w = totalModules * moduleWidth;
  const textH = showText ? 16 : 0;
  const h = height + textH;

  let x = quietZone * moduleWidth;
  let bars = '';
  widths.forEach((mw, i) => {
    const bw = mw * moduleWidth;
    if (i % 2 === 0) bars += `<rect x="${x}" y="0" width="${bw}" height="${height}" fill="#111"/>`;
    x += bw;
  });

  const text = showText
    ? `<text x="${w / 2}" y="${height + 13}" text-anchor="middle" font-family="monospace" font-size="12" fill="#111">${value}</text>`
    : '';

  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${w} ${h}" width="${w}" height="${h}" role="img" aria-label="${value}"><rect width="${w}" height="${h}" fill="#fff"/>${bars}${text}</svg>`;
}
