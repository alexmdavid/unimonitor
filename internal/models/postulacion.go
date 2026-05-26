package models

import "time"

type Postulacion struct {
	ID             int
	PlazaID        int
	EstudianteID   int
	Estado         string
	Observaciones  string
	Documentos     string
	Progreso       int
	Plaza          *Plaza
	CreatedAt      time.Time
}
