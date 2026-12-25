import { request } from './request';

export interface User {
  email: string;
}

export type AuthAction = 'login' | 'signup';

export const fetchSession = async () => (await request<{ user: User | null }>('/api/auth/me')).user;

export const authenticate = async (action: AuthAction, email: string, password: string) =>
  (await request<{ user: User }>(`/api/auth/${action}`, 'POST', { email, password })).user;

export const logOut = () => request('/api/auth/logout', 'POST');
