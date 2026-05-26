package models

import "time"

type Plaza struct {
	ID               int
	DocenteID        int
	NombreDocente    string
	Asignatura       string
	CodigoAsignatura string
	PeriodoAcademico string
	NumPlazas        int
	Justificacion    string
	Requisitos       string
	Modalidad        string
	Horario          string
	FechaCierre      time.Time
	Estado           string
	MotivoRechazo    string
	Postulantes      int
	CreatedAt        time.Time
}
