package db

import (
	"database/sql"
	"os"
)

// Connect opens a PostgreSQL connection pool.
func Connect(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	return db, db.Ping()
}

// RunMigrations initializes the database schema from the SQL migration files.
func RunMigrations(db *sql.DB) error {
	script, err := os.ReadFile("migrations/001_init.sql")
	if err != nil {
		return err
	}

	_, err = db.Exec(string(script))
	return err
}

// SeedAdmin creates default demo users for admin, docentes, estudiantes and monitor roles.
func SeedAdmin(db *sql.DB) error {
	users := []struct {
		Nombre       string
		Email        string
		PasswordHash string
		Rol          string
	}{
		{"Administrador", "admin@unimonitor.local", "240be518fabd2724ddb6f04eeb1da5967448d7e831c08c8fa822809f74c720a9", "admin"},
		{"Docente María", "docente1@unimonitor.local", "9228105f4ea40ae4b70fde55ee2caf4495c1f188333c41ef566417ab04819f56", "docente"},
		{"Docente Carlos", "docente2@unimonitor.local", "9228105f4ea40ae4b70fde55ee2caf4495c1f188333c41ef566417ab04819f56", "docente"},
		{"Estudiante Ana", "estudiante1@unimonitor.local", "2e63a1090735f47213fea3b974418e3e42437325f313b3d3d2f6238cc22298f9", "estudiante"},
		{"Estudiante Juan", "estudiante2@unimonitor.local", "2e63a1090735f47213fea3b974418e3e42437325f313b3d3d2f6238cc22298f9", "estudiante"},
		{"Monitor Luis", "monitor1@unimonitor.local", "d4120d4f638a4bdd0f397e975b71b117583f4fdb35c60aeb5416fa922651a465", "monitor"},
	}

	for _, u := range users {
		if _, err := db.Exec(`
			INSERT INTO usuarios (nombre, email, password_hash, rol)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (email) DO UPDATE SET nombre = EXCLUDED.nombre, password_hash = EXCLUDED.password_hash, rol = EXCLUDED.rol
		`, u.Nombre, u.Email, u.PasswordHash, u.Rol); err != nil {
			return err
		}
	}

	return nil
}
