import { Routes, Route } from 'react-router-dom'
import Dashboard from '../pages/Dashboard'
import DocentePlazas from '../pages/DocentePlazas'
import './Layout.css'

function Layout({ user }) {
  return (
    <div className="layout">
      <aside className="sidebar">
        <div className="brand">
          <h1>UniMonitor</h1>
        </div>
        <nav>
          <a href="/dashboard">Inicio</a>
          {user.rol === 'docente' && (
            <>
              <a href="/docente/plazas">Plazas</a>
              <a href="/docente/calendario">Calendario</a>
            </>
          )}
          {user.rol === 'estudiante' && (
            <>
              <a href="/estudiante/plazas">Plazas</a>
              <a href="/estudiante/postulaciones">Postulaciones</a>
            </>
          )}
          {user.rol === 'monitor' && (
            <>
              <a href="/monitor/sesiones">Sesiones</a>
              <a href="/monitor/calendario">Calendario</a>
            </>
          )}
          {user.rol === 'admin' && (
            <>
              <a href="/admin/dashboard">Dashboard</a>
              <a href="/admin/plazas">Plazas</a>
              <a href="/admin/usuarios">Usuarios</a>
            </>
          )}
          <a href="/notificaciones">Notificaciones</a>
          <button onClick={() => window.location.href = '/logout'} className="btn-logout">
            Cerrar sesión
          </button>
        </nav>
      </aside>

      <main className="main-content">
        <header className="topbar">
          <div>
            <h2 className="page-title">UniMonitor</h2>
            <p className="page-subtitle">Gestiona tu flujo académico desde un panel moderno y organizado.</p>
          </div>
          <div className="user-info">
            <span>{user.nombre} · {user.rol}</span>
          </div>
        </header>

        <section className="content">
          <Routes>
            <Route path="/" element={<Dashboard user={user} />} />
            <Route path="/dashboard" element={<Dashboard user={user} />} />
            <Route path="/docente/plazas" element={<DocentePlazas user={user} />} />
            {/* Más rutas aquí */}
          </Routes>
        </section>
      </main>
    </div>
  )
}

export default Layout
