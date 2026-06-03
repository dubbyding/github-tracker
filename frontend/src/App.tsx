import { useEffect, useState } from 'react';
import { getMe, loginUrl, logout, type Me } from './lib/api';

export default function App() {
  const [me, setMe] = useState<Me | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    getMe()
      .then(setMe)
      .catch(() => setMe(null))
      .finally(() => setLoading(false));
  }, []);

  if (loading) {
    return <p>Loading…</p>;
  }

  if (!me) {
    return (
      <main>
        <h1>github-tracker</h1>
        <a href={loginUrl()}>Sign in with GitHub</a>
      </main>
    );
  }

  return (
    <main>
      <h1>github-tracker</h1>
      <p>
        Signed in as <strong>{me.login}</strong>
      </p>
      <h2>Your companies</h2>
      {me.tenants.length === 0 ? (
        <p>No companies yet.</p>
      ) : (
        <ul>
          {me.tenants.map((t) => (
            <li key={t.id}>
              {t.name} — {t.role}
            </li>
          ))}
        </ul>
      )}
      <button
        onClick={async () => {
          await logout();
          setMe(null);
        }}
      >
        Sign out
      </button>
    </main>
  );
}
