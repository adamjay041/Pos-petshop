import withSerwistInit from '@serwist/next';

// Service worker hanya di production build — saat dev, HMR & SW saling ganggu.
const withSerwist = withSerwistInit({
  swSrc: 'app/sw.ts',
  swDest: 'public/sw.js',
  disable: process.env.NODE_ENV === 'development',
});

/** @type {import('next').NextConfig} */
const nextConfig = {
  output: 'standalone',
};

export default withSerwist(nextConfig);
