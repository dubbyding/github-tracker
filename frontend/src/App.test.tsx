import { render, screen, waitFor } from '@testing-library/react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import App from './App';
import * as api from './lib/api';

describe('App', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
    vi.spyOn(api, 'loginUrl').mockReturnValue('http://api.test/auth/github/login');
  });

  it('shows sign-in when not authenticated', async () => {
    vi.spyOn(api, 'getMe').mockRejectedValue(new Error('401'));
    render(<App />);
    await waitFor(() => expect(screen.getByText('Sign in with GitHub')).toBeInTheDocument());
  });

  it('shows the user and tenants when authenticated', async () => {
    vi.spyOn(api, 'getMe').mockResolvedValue({
      id: 'u1',
      login: 'octocat',
      name: 'Octo',
      email: 'o@x.com',
      avatarUrl: '',
      tenants: [{ id: 't1', name: 'Acme', role: 'owner' }],
    });
    render(<App />);
    await waitFor(() => expect(screen.getByText(/Signed in as/)).toBeInTheDocument());
    expect(screen.getByText(/Acme/)).toBeInTheDocument();
  });
});
