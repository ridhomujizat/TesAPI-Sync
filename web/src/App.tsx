import { useEffect, useState } from 'react'
import './App.css'

type Capabilities = {
  service: string
  version: string
  apiVersions: string[]
  entitySchemaVersions: number[]
  features: string[]
}

function App() {
  const [capabilities, setCapabilities] = useState<Capabilities | null>(null)
  const [online, setOnline] = useState<boolean | null>(null)
  const [connectionLinkOpened] = useState(() => {
    const found = new URLSearchParams(window.location.hash.slice(1)).has(
      'enrollment',
    )
    if (found) window.history.replaceState(null, '', window.location.pathname)
    return found
  })

  useEffect(() => {
    Promise.all([
      fetch('/healthz').then((response) => response.ok),
      fetch('/v1/capabilities').then((response) => {
        if (!response.ok) throw new Error('Capabilities unavailable')
        return response.json() as Promise<Capabilities>
      }),
    ])
      .then(([healthy, data]) => {
        setOnline(healthy)
        setCapabilities(data)
      })
      .catch(() => setOnline(false))
  }, [])

  return (
    <main className="shell">
      <header className="masthead">
        <a className="brand" href="/" aria-label="TesAPI Sync home">
          <img src="/tesapi-logo.svg" alt="" />
          <span>TesAPI Sync</span>
        </a>
        <div className={`status ${online === false ? 'offline' : ''}`}>
          <i aria-hidden="true" />
          {online === null ? 'Checking' : online ? 'Operational' : 'Unavailable'}
        </div>
      </header>

      <section className="hero">
        <p className="eyebrow">SELF-HOSTED WORKSPACE RELAY / API V1</p>
        <h1>Your API workspace,<br />under your control.</h1>
        <p className="lede">
          Accountless team synchronization for TesAPI. Local-first edits,
          explicit conflicts, and device-scoped access from infrastructure you own.
        </p>
      </section>

      {connectionLinkOpened && (
        <section className="notice" role="status">
          <strong>Connection link protected</strong>
          <span>
            The enrollment fragment was removed from this browser. Paste the
            original link into the TesAPI desktop app to connect.
          </span>
        </section>
      )}

      <section className="grid" aria-label="Server information">
        <article className="panel identity">
          <span className="panel-number">01</span>
          <h2>Independent releases</h2>
          <p>
            Desktop and server versions move separately. Compatibility is
            negotiated through the stable API contract.
          </p>
          <dl>
            <div><dt>Server</dt><dd>{capabilities?.version ?? 'dev'}</dd></div>
            <div><dt>API</dt><dd>{capabilities?.apiVersions?.join(', ') ?? 'v1'}</dd></div>
            <div><dt>Schema</dt><dd>{capabilities?.entitySchemaVersions?.join(', ') ?? '1'}</dd></div>
          </dl>
        </article>

        <article className="panel flow">
          <span className="panel-number">02</span>
          <h2>Connect a workspace</h2>
          <ol>
            <li><b>Deploy</b><span>Run the official Docker Compose stack.</span></li>
            <li><b>Issue</b><span>Create a one-time owner connection URL.</span></li>
            <li><b>Paste</b><span>Open TesAPI and connect without an account.</span></li>
          </ol>
        </article>
      </section>

      <footer>
        <span>{capabilities?.service ?? 'tesapi-sync'}</span>
        <a href="https://github.com/ridhomujizat/TesAPI-Sync">Source code</a>
      </footer>
    </main>
  )
}

export default App

