import { useEffect, useState } from 'react'

function DocentePlazas() {
  const [plazas, setPlazas] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetch('/api/docente/plazas')
      .then(r => r.json())
      .then(data => setPlazas(data.plazas || []))
      .finally(() => setLoading(false))
  }, [])

  if (loading) return <div>Cargando plazas...</div>

  return (
    <div className="plazas-container">
      <h3>Mis plazas</h3>
      {plazas.length === 0 ? (
        <p>No tienes plazas creadas aún.</p>
      ) : (
        <div className="plazas-grid">
          {plazas.map(plaza => (
            <div key={plaza.id} className="card">
              <h4>{plaza.nombre}</h4>
              <p>{plaza.descripcion}</p>
              <small>Postulantes: {plaza.total_postulantes}</small>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

export default DocentePlazas
