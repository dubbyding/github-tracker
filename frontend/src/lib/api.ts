// Central API client. Components must call the backend through here, never fetch inline.

const BASE_URL = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080';

export interface Health {
  status: string;
  version: string;
}

async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`);
  if (!res.ok) {
    throw new Error(`request failed: ${res.status} ${res.statusText}`);
  }
  return (await res.json()) as T;
}

export function getHealth(): Promise<Health> {
  return getJSON<Health>('/healthz');
}

export interface MeTenant {
  id: string;
  name: string;
  role: string;
}

export interface Me {
  id: string;
  login: string;
  name: string;
  email: string;
  avatarUrl: string;
  tenants: MeTenant[];
}

async function getJSONCreds<T>(path: string): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, { credentials: 'include' });
  if (!res.ok) {
    throw new Error(`request failed: ${res.status} ${res.statusText}`);
  }
  return (await res.json()) as T;
}

export function getMe(): Promise<Me> {
  return getJSONCreds<Me>('/api/me');
}

export function loginUrl(): string {
  return `${BASE_URL}/auth/github/login`;
}

export async function logout(): Promise<void> {
  await fetch(`${BASE_URL}/auth/logout`, { method: 'POST', credentials: 'include' });
}

export async function createTenant(name: string): Promise<MeTenant> {
  const res = await fetch(`${BASE_URL}/api/tenants`, {
    method: 'POST',
    credentials: 'include',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name }),
  });
  if (!res.ok) {
    throw new Error(`request failed: ${res.status} ${res.statusText}`);
  }
  return (await res.json()) as MeTenant;
}
