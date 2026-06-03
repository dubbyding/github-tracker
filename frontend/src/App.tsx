import { useEffect, useState } from 'react';
import { getHealth, type Health } from './lib/api';

export default function App() {
  const [health, setHealth] = useState<Health | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    getHealth()
      .then((h) => {
        if (active) setHealth(h);
      })
      .catch((e: unknown) => {
        if (active) setError(e instanceof Error ? e.message : 'unknown error');
      });
    return () => {
      active = false;
    };
  }, []);

  return (
    <main>
      <h1>github-tracker</h1>
      {error && <p role="alert">Backend unreachable: {error}</p>}
      {health ? (
        <p>
          Backend status: <strong>{health.status}</strong> (v{health.version})
        </p>
      ) : (
        !error && <p>Checking backend…</p>
      )}
    </main>
  );
}
