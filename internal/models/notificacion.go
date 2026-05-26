package models

import "time"

type Notificacion struct {
	ID        int
	UsuarioID int
	Tipo      string
	Titulo    string
	Mensaje   string
	Leida     bool
	CreatedAt time.Time
}
