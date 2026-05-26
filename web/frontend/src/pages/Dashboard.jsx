function Dashboard({ user }) {
  return (
    <div className="dashboard">
      <h3>Bienvenido, {user.nombre}</h3>
      <p>Panel principal para {user.rol}</p>
      <div className="dashboard-grid">
        <div className="card">
          <h4>Inicio rápido</h4>
          <p>Gestiona tu flujo académico desde esta vista única.</p>
        </div>
      </div>
    </div>
  )
}

export default Dashboard
