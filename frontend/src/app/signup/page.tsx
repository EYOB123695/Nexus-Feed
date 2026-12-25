import type { Metadata } from 'next';
import AuthPage from '@/components/account/AuthPage';

export const metadata: Metadata = { title: 'Create your account | Nexus-Feed' };

export default function Page() {
  return <AuthPage action="signup" />;
}
