package repository

import (
	"database/sql"

	"github.com/unimonitor/internal/models"
)

type SesionRepo struct {
	db *sql.DB
}

func NewSesionRepo(db *sql.DB) *SesionRepo {
	return &SesionRepo{db: db}
}

func (r *SesionRepo) GetByMonitor(monitorID int) ([]models.Sesion, error) {
	rows, err := r.db.Query(`SELECT s.id, s.asignacion_id, s.solicitante_id, s.tema, s.descripcion, s.fecha_propuesta, s.modalidad, s.estado, s.prioridad, s.created_at FROM sesiones s JOIN asignaciones a ON s.asignacion_id = a.id WHERE a.monitor_id = $1 ORDER BY s.fecha_propuesta DESC`, monitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sesiones []models.Sesion
	for rows.Next() {
		var s models.Sesion
		if err := rows.Scan(&s.ID, &s.AsignacionID, &s.SolicitanteID, &s.Tema, &s.Descripcion, &s.FechaPropuesta, &s.Modalidad, &s.Estado, &s.Prioridad, &s.CreatedAt); err != nil {
			return nil, err
		}
		sesiones = append(sesiones, s)
	}
	return sesiones, rows.Err()
}

func (r *SesionRepo) Create(sesion *models.Sesion) error {
	query := `INSERT INTO sesiones (asignacion_id, solicitante_id, tema, descripcion, fecha_propuesta, modalidad, estado, prioridad) VALUES ($1, $2, $3, $4, $5, $6, 'pendiente', $7) RETURNING id`
	return r.db.QueryRow(query, sesion.AsignacionID, sesion.SolicitanteID, sesion.Tema, sesion.Descripcion, sesion.FechaPropuesta, sesion.Modalidad, sesion.Prioridad).Scan(&sesion.ID)
}

func (r *SesionRepo) UpdateEstado(id int, estado string) error {
	_, err := r.db.Exec(`UPDATE sesiones SET estado = $1 WHERE id = $2`, estado, id)
	return err
}
