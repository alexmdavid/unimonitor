package models

import "time"

type Asignacion struct {
	ID        int
	PlazaID   int
	MonitorID int
	Activo    bool
	CreatedAt time.Time
}
