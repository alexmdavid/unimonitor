import { useState } from 'react'

function Login() {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e) => {
    e.preventDefault()
    setLoading(true)
    setError('')

    try {
      const res = await fetch('/api/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password }),
      })
      const data = await res.json()
      if (res.ok) {
        window.location.href = '/dashboard'
      } else {
        setError(data.message || 'Error al iniciar sesión')
      }
    } catch (err) {
      setError('Error de conexión')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-container">
      <form className="login-form" onSubmit={handleSubmit}>
        <h1>UniMonitor</h1>
        <h2>Iniciar sesión</h2>
        {error && <div className="error">{error}</div>}
        <input
          type="email"
          placeholder="Correo electrónico"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          required
        />
        <input
          type="password"
          placeholder="Contraseña"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          required
        />
        <button type="submit" disabled={loading}>
          {loading ? 'Cargando...' : 'Iniciar sesión'}
        </button>
      </form>

      <style>{`
        .login-container {
          display: flex;
          align-items: center;
          justify-content: center;
          height: 100vh;
          background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
        }
        .login-form {
          background: white;
          padding: 2rem;
          border-radius: 0.5rem;
          box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
          width: 100%;
          max-width: 400px;
        }
        .login-form h1 {
          text-align: center;
          margin-bottom: 0.5rem;
          color: #667eea;
        }
        .login-form h2 {
          text-align: center;
          font-size: 1.3em;
          margin-bottom: 2rem;
        }
        .login-form input {
          width: 100%;
          margin-bottom: 1rem;
          padding: 0.75rem;
          border: 1px solid #ddd;
          border-radius: 0.25rem;
        }
        .login-form button {
          width: 100%;
          padding: 0.75rem;
          background-color: #667eea;
          color: white;
          border: none;
          border-radius: 0.25rem;
          font-weight: bold;
          cursor: pointer;
        }
        .login-form button:hover {
          background-color: #5568d3;
        }
        .error {
          color: #e74c3c;
          background-color: #fadbd8;
          padding: 0.75rem;
          border-radius: 0.25rem;
          margin-bottom: 1rem;
        }
      `}</style>
    </div>
  )
}

export default Login
