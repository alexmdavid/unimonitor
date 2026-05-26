package repository

import (
	"database/sql"

	"github.com/unimonitor/internal/models"
)

type PostulacionRepo struct {
	db *sql.DB
}

func NewPostulacionRepo(db *sql.DB) *PostulacionRepo {
	return &PostulacionRepo{db: db}
}

func (r *PostulacionRepo) GetByEstudiante(estudianteID int) ([]models.Postulacion, error) {
	rows, err := r.db.Query(`SELECT id, plaza_id, estudiante_id, estado, observaciones, documentos, progreso_evaluacion, created_at FROM postulaciones WHERE estudiante_id = $1 ORDER BY created_at DESC`, estudianteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var postulaciones []models.Postulacion
	for rows.Next() {
		var p models.Postulacion
		if err := rows.Scan(&p.ID, &p.PlazaID, &p.EstudianteID, &p.Estado, &p.Observaciones, &p.Documentos, &p.Progreso, &p.CreatedAt); err != nil {
			return nil, err
		}
		postulaciones = append(postulaciones, p)
	}
	return postulaciones, rows.Err()
}

func (r *PostulacionRepo) GetByPlazaAndEstudiante(plazaID, estudianteID int) (*models.Postulacion, error) {
	row := r.db.QueryRow(`SELECT id, plaza_id, estudiante_id, estado, observaciones, documentos, progreso_evaluacion, created_at FROM postulaciones WHERE plaza_id = $1 AND estudiante_id = $2`, plazaID, estudianteID)
	p := &models.Postulacion{}
	if err := row.Scan(&p.ID, &p.PlazaID, &p.EstudianteID, &p.Estado, &p.Observaciones, &p.Documentos, &p.Progreso, &p.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func (r *PostulacionRepo) GetByPlaza(plazaID int) ([]models.Postulacion, error) {
	rows, err := r.db.Query(`SELECT id, plaza_id, estudiante_id, estado, observaciones, documentos, progreso_evaluacion, created_at FROM postulaciones WHERE plaza_id = $1 ORDER BY created_at DESC`, plazaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var postulaciones []models.Postulacion
	for rows.Next() {
		var p models.Postulacion
		if err := rows.Scan(&p.ID, &p.PlazaID, &p.EstudianteID, &p.Estado, &p.Observaciones, &p.Documentos, &p.Progreso, &p.CreatedAt); err != nil {
			return nil, err
		}
		postulaciones = append(postulaciones, p)
	}
	return postulaciones, rows.Err()
}

func (r *PostulacionRepo) Create(post *models.Postulacion) error {
	query := `INSERT INTO postulaciones (plaza_id, estudiante_id, estado, observaciones, documentos, progreso_evaluacion) VALUES ($1, $2, 'en_evaluacion', $3, $4, 0) RETURNING id`
	return r.db.QueryRow(query, post.PlazaID, post.EstudianteID, post.Observaciones, post.Documentos).Scan(&post.ID)
}

func (r *PostulacionRepo) GetByID(id int) (*models.Postulacion, error) {
	row := r.db.QueryRow(`SELECT id, plaza_id, estudiante_id, estado, observaciones, documentos, progreso_evaluacion, created_at FROM postulaciones WHERE id = $1`, id)
	p := &models.Postulacion{}
	if err := row.Scan(&p.ID, &p.PlazaID, &p.EstudianteID, &p.Estado, &p.Observaciones, &p.Documentos, &p.Progreso, &p.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return p, nil
}

func (r *PostulacionRepo) UpdateEstado(id int, estado string) error {
	_, err := r.db.Exec(`UPDATE postulaciones SET estado = $1 WHERE id = $2`, estado, id)
	return err
}

func (r *PostulacionRepo) RejectByPlaza(plazaID int) error {
	_, err := r.db.Exec(`UPDATE postulaciones SET estado = 'rechazada' WHERE plaza_id = $1 AND estado = 'en_evaluacion'`, plazaID)
	return err
}
