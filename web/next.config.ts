import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: 'standalone',
  async redirects() {
    return [
      { source: '/events', destination: '/admin/events', permanent: true },
      { source: '/events/new', destination: '/admin/events/new', permanent: true },
      { source: '/transactions', destination: '/admin/transactions', permanent: true },
      { source: '/transactions/new', destination: '/admin/transactions/new', permanent: true },
      { source: '/tiers', destination: '/admin/tiers', permanent: true },
      { source: '/settings', destination: '/admin/settings', permanent: true },
      { source: '/scanner', destination: '/admin/validate', permanent: true },
    ];
  },
};

export default nextConfig;
