import type { Metadata } from 'next';
import AuthPage from '@/components/account/AuthPage';

export const metadata: Metadata = { title: 'Sign in | Nexus-Feed' };

export default function Page() {
  return <AuthPage action="login" />;
}
