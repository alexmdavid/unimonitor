package repository

import (
	"database/sql"

	"github.com/unimonitor/internal/models"
)

type NotificacionRepo struct {
	db *sql.DB
}

func NewNotificacionRepo(db *sql.DB) *NotificacionRepo {
	return &NotificacionRepo{db: db}
}

func (r *NotificacionRepo) Create(notif *models.Notificacion) error {
	query := `INSERT INTO notificaciones (usuario_id, tipo, titulo, mensaje, leida) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	return r.db.QueryRow(query, notif.UsuarioID, notif.Tipo, notif.Titulo, notif.Mensaje, false).Scan(&notif.ID)
}

func (r *NotificacionRepo) GetByUsuario(usuarioID int) ([]models.Notificacion, error) {
	rows, err := r.db.Query(`SELECT id, usuario_id, tipo, titulo, mensaje, leida, created_at FROM notificaciones WHERE usuario_id = $1 ORDER BY created_at DESC`, usuarioID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifs []models.Notificacion
	for rows.Next() {
		var n models.Notificacion
		if err := rows.Scan(&n.ID, &n.UsuarioID, &n.Tipo, &n.Titulo, &n.Mensaje, &n.Leida, &n.CreatedAt); err != nil {
			return nil, err
		}
		notifs = append(notifs, n)
	}
	return notifs, rows.Err()
}

func (r *NotificacionRepo) CountNoLeidas(usuarioID int) (int, error) {
	row := r.db.QueryRow(`SELECT COUNT(*) FROM notificaciones WHERE usuario_id = $1 AND leida = false`, usuarioID)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
