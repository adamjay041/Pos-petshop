import type { Config } from 'tailwindcss';

const config: Config = {
  content: ['./app/**/*.{ts,tsx}', './components/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        brand: {
          50: '#f0faf4',
          100: '#dbf2e3',
          500: '#2f9e5f',
          600: '#238a4f',
          700: '#1d6f41',
        },
      },
    },
  },
  plugins: [],
};

export default config;
