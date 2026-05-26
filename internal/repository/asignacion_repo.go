package repository

import (
	"database/sql"

	"github.com/unimonitor/internal/models"
)

type AsignacionRepo struct {
	db *sql.DB
}

func NewAsignacionRepo(db *sql.DB) *AsignacionRepo {
	return &AsignacionRepo{db: db}
}

func (r *AsignacionRepo) Create(asignacion *models.Asignacion) error {
	query := `INSERT INTO asignaciones (plaza_id, monitor_id, activo) VALUES ($1, $2, true) RETURNING id`
	return r.db.QueryRow(query, asignacion.PlazaID, asignacion.MonitorID).Scan(&asignacion.ID)
}
