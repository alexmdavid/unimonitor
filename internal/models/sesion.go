package models

import "time"

type Sesion struct {
	ID           int
	AsignacionID int
	SolicitanteID int
	Tema         string
	Descripcion  string
	FechaPropuesta time.Time
	Modalidad    string
	Estado       string
	Prioridad    string
	CreatedAt    time.Time
}
