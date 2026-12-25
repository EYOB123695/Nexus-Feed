import type { NextConfig } from 'next';

const backendUrl = (process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080').replace(/\/+$/, '');

const nextConfig: NextConfig = {
  // Account requests go through this site so the session cookie belongs to it.
  // Browsers block cookies that belong to a different site than the page.
  async rewrites() {
    return [{ source: '/api/auth/:path*', destination: `${backendUrl}/api/auth/:path*` }];
  },
};

export default nextConfig;
