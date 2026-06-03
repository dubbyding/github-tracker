import { render, screen, waitFor } from '@testing-library/react';
import { afterEach, expect, test, vi } from 'vitest';
import App from './App';

afterEach(() => {
  vi.restoreAllMocks();
});

test('renders backend health once loaded', async () => {
  vi.spyOn(globalThis, 'fetch').mockResolvedValue(
    new Response(JSON.stringify({ status: 'ok', version: '1.0.0' }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    }),
  );

  render(<App />);

  await waitFor(() => {
    expect(screen.getByText(/ok/i)).toBeInTheDocument();
  });
  expect(screen.getByText(/v1\.0\.0/)).toBeInTheDocument();
});

test('shows an alert when the backend is unreachable', async () => {
  vi.spyOn(globalThis, 'fetch').mockRejectedValue(new Error('network down'));

  render(<App />);

  await waitFor(() => {
    expect(screen.getByRole('alert')).toHaveTextContent(/network down/i);
  });
});
