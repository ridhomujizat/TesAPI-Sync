import { useEffect, useState, type FormEvent } from 'react'
import './App.css'

type Capabilities = {
  service: string
  version: string
  apiVersions: string[]
  entitySchemaVersions: number[]
  features: string[]
}

type CreatedWorkspace = {
  workspace: { id: string; name: string }
  role: string
  expiresAt: string
  connectionUrl: string
}

function App() {
  const [capabilities, setCapabilities] = useState<Capabilities | null>(null)
  const [online, setOnline] = useState<boolean | null>(null)
  const [operatorToken, setOperatorToken] = useState('')
  const [enrollmentKey, setEnrollmentKey] = useState('')
  const [expiry, setExpiry] = useState('60')
  const [creating, setCreating] = useState(false)
  const [createError, setCreateError] = useState('')
  const [created, setCreated] = useState<CreatedWorkspace | null>(null)
  const [copied, setCopied] = useState(false)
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

  const createWorkspace = async (event: FormEvent) => {
    event.preventDefault()
    const expiresInMinutes = Number(expiry)
    if (!enrollmentKey.trim().startsWith('tesapi-ek1.') || !Number.isInteger(expiresInMinutes) || expiresInMinutes < 5 || expiresInMinutes > 1440) {
      setCreateError('Paste a valid TesAPI enrollment key and choose an expiry from 5 to 1440 minutes.')
      return
    }
    setCreating(true)
    setCreateError('')
    setCreated(null)
    setCopied(false)
    try {
      const response = await fetch('/v1/operator/workspaces', {
        method: 'POST',
        headers: { Authorization: `Bearer ${operatorToken}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({ enrollmentKey: enrollmentKey.trim(), expiresInMinutes }),
      })
      const body = await response.json()
      if (!response.ok) throw new Error(body?.error?.message || 'Workspace creation failed')
      setCreated(body as CreatedWorkspace)
      setEnrollmentKey('')
    } catch (error) {
      setCreateError(error instanceof Error ? error.message : 'Workspace creation failed')
    } finally {
      setCreating(false)
    }
  }

  const copyConnection = async () => {
    if (!created) return
    try {
      await navigator.clipboard.writeText(created.connectionUrl)
      setCopied(true)
    } catch {
      setCreateError('Could not copy the connection link.')
    }
  }

  const operatorReady = capabilities?.features?.includes('operator-provisioning') === true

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

      <section className="provision" aria-labelledby="provision-title">
        <div className="provision-copy"><p className="eyebrow">CONNECT TESAPI</p><h2 id="provision-title">Exchange enrollment key</h2><p>Create the key in TesAPI, paste it here, then copy the generated sync URL back into the app. The operator token and key stay only in this browser tab.</p></div>
        {!operatorReady ? <div className="provision-disabled"><strong>Operator provisioning is disabled</strong><span>Set <code>TESAPI_OPERATOR_TOKEN</code> on the server and restart it, or use the admin CLI.</span></div> : <form onSubmit={createWorkspace}>
          <label><span>Operator token</span><input type="password" autoComplete="off" value={operatorToken} onChange={(event) => setOperatorToken(event.target.value)} placeholder="Deployment operator token" /></label>
          <label><span>TesAPI enrollment key</span><textarea rows={4} spellCheck={false} value={enrollmentKey} onChange={(event) => setEnrollmentKey(event.target.value)} placeholder="tesapi-ek1.…" /></label>
          <label className="provision-expiry"><span>Sync URL expiry (minutes)</span><input type="number" min="5" max="1440" value={expiry} onChange={(event) => setExpiry(event.target.value)} /></label>
          {created && <div className="provision-result"><strong>{created.workspace.name} created</strong><span>Copy this owner link now. It is not stored by the dashboard.</span><div><code>{created.connectionUrl}</code><button type="button" onClick={() => void copyConnection()}>{copied ? 'Copied' : 'Copy link'}</button></div><small>Expires {new Date(created.expiresAt).toLocaleString()}</small></div>}
          {createError && <p className="form-error" role="alert">{createError}</p>}
          <button className="create-button" disabled={creating || !operatorToken || !enrollmentKey.trim()}>{creating ? 'Creating…' : 'Generate sync URL'}</button>
        </form>}
      </section>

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
