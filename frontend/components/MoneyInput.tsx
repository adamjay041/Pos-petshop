'use client';

// Input angka uang dengan pemisah ribuan otomatis saat mengetik (format id-ID: 12.500).
// State pemanggil tetap menyimpan string digit mentah ('12500') agar parseInt tetap bekerja.
export default function MoneyInput({
  value,
  onChange,
  className = 'input',
  placeholder = '0',
  required,
  autoFocus,
}: {
  value: string;
  onChange: (raw: string) => void;
  className?: string;
  placeholder?: string;
  required?: boolean;
  autoFocus?: boolean;
}) {
  const digits = value.replace(/\D/g, '');
  const display = digits ? Number(digits).toLocaleString('id-ID') : '';
  return (
    <input
      type="text"
      inputMode="numeric"
      className={className}
      placeholder={placeholder}
      required={required}
      autoFocus={autoFocus}
      value={display}
      onChange={(e) => onChange(e.target.value.replace(/\D/g, ''))}
    />
  );
}
