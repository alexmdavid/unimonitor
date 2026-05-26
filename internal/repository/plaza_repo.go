package repository

import (
	"database/sql"

	"github.com/unimonitor/internal/models"
)

type PlazaRepo struct {
	db *sql.DB
}

func NewPlazaRepo(db *sql.DB) *PlazaRepo {
	return &PlazaRepo{db: db}
}

func (r *PlazaRepo) GetByDocente(docenteID int) ([]models.Plaza, error) {
	rows, err := r.db.Query(`SELECT id, docente_id, asignatura, codigo_asignatura, periodo_academico, num_plazas, justificacion, requisitos, modalidad, horario, fecha_cierre, estado, motivo_rechazo, created_at FROM plazas WHERE docente_id = $1 ORDER BY created_at DESC`, docenteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plazas []models.Plaza
	for rows.Next() {
		var p models.Plaza
		if err := rows.Scan(&p.ID, &p.DocenteID, &p.Asignatura, &p.CodigoAsignatura, &p.PeriodoAcademico, &p.NumPlazas, &p.Justificacion, &p.Requisitos, &p.Modalidad, &p.Horario, &p.FechaCierre, &p.Estado, &p.MotivoRechazo, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.Postulantes, _ = r.CountPostulantes(p.ID)
		plazas = append(plazas, p)
	}
	return plazas, rows.Err()
}

func (r *PlazaRepo) GetAllPublicas() ([]models.Plaza, error) {
	rows, err := r.db.Query(`SELECT p.id, p.docente_id, u.nombre, p.asignatura, p.codigo_asignatura, p.periodo_academico, p.num_plazas, p.justificacion, p.requisitos, p.modalidad, p.horario, p.fecha_cierre, p.estado, p.motivo_rechazo, p.created_at FROM plazas p JOIN usuarios u ON p.docente_id = u.id WHERE p.estado = 'publicada' ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plazas []models.Plaza
	for rows.Next() {
		var p models.Plaza
		if err := rows.Scan(&p.ID, &p.DocenteID, &p.NombreDocente, &p.Asignatura, &p.CodigoAsignatura, &p.PeriodoAcademico, &p.NumPlazas, &p.Justificacion, &p.Requisitos, &p.Modalidad, &p.Horario, &p.FechaCierre, &p.Estado, &p.MotivoRechazo, &p.CreatedAt); err != nil {
			return nil, err
		}
		plazas = append(plazas, p)
	}
	return plazas, rows.Err()
}

func (r *PlazaRepo) GetByID(id int) (*models.Plaza, error) {
	row := r.db.QueryRow(`SELECT id, docente_id, asignatura, codigo_asignatura, periodo_academico, num_plazas, justificacion, requisitos, modalidad, horario, fecha_cierre, estado, motivo_rechazo, created_at FROM plazas WHERE id = $1`, id)
	p := &models.Plaza{}
	if err := row.Scan(&p.ID, &p.DocenteID, &p.Asignatura, &p.CodigoAsignatura, &p.PeriodoAcademico, &p.NumPlazas, &p.Justificacion, &p.Requisitos, &p.Modalidad, &p.Horario, &p.FechaCierre, &p.Estado, &p.MotivoRechazo, &p.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	p.Postulantes, _ = r.CountPostulantes(p.ID)
	return p, nil
}

func (r *PlazaRepo) GetAdminList() ([]models.Plaza, error) {
	rows, err := r.db.Query(`SELECT p.id, p.docente_id, u.nombre, p.asignatura, p.codigo_asignatura, p.periodo_academico, p.num_plazas, p.justificacion, p.requisitos, p.modalidad, p.horario, p.fecha_cierre, p.estado, p.motivo_rechazo, p.created_at FROM plazas p JOIN usuarios u ON p.docente_id = u.id WHERE p.estado IN ('pendiente', 'publicada', 'aprobada', 'rechazada') ORDER BY p.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plazas []models.Plaza
	for rows.Next() {
		var p models.Plaza
		if err := rows.Scan(&p.ID, &p.DocenteID, &p.NombreDocente, &p.Asignatura, &p.CodigoAsignatura, &p.PeriodoAcademico, &p.NumPlazas, &p.Justificacion, &p.Requisitos, &p.Modalidad, &p.Horario, &p.FechaCierre, &p.Estado, &p.MotivoRechazo, &p.CreatedAt); err != nil {
			return nil, err
		}
		plazas = append(plazas, p)
	}
	return plazas, rows.Err()
}

func (r *PlazaRepo) Create(plaza *models.Plaza) error {
	query := `INSERT INTO plazas (docente_id, asignatura, codigo_asignatura, periodo_academico, num_plazas, justificacion, requisitos, modalidad, horario, fecha_cierre, estado) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'pendiente') RETURNING id`
	return r.db.QueryRow(query, plaza.DocenteID, plaza.Asignatura, plaza.CodigoAsignatura, plaza.PeriodoAcademico, plaza.NumPlazas, plaza.Justificacion, plaza.Requisitos, plaza.Modalidad, plaza.Horario, plaza.FechaCierre).Scan(&plaza.ID)
}

func (r *PlazaRepo) UpdateEstado(id int, estado, motivo string) error {
	_, err := r.db.Exec(`UPDATE plazas SET estado = $1, motivo_rechazo = $2 WHERE id = $3`, estado, motivo, id)
	return err
}

func (r *PlazaRepo) CountPostulantes(plazaID int) (int, error) {
	row := r.db.QueryRow(`SELECT COUNT(*) FROM postulaciones WHERE plaza_id = $1`, plazaID)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
