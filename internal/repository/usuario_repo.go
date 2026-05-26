package repository

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"

	"github.com/unimonitor/internal/models"
)

type UsuarioRepo struct {
	db *sql.DB
}

func NewUsuarioRepo(db *sql.DB) *UsuarioRepo {
	return &UsuarioRepo{db: db}
}

func (r *UsuarioRepo) GetByEmail(email string) (*models.Usuario, error) {
	row := r.db.QueryRow(`SELECT id, nombre, email, password_hash, rol FROM usuarios WHERE email = $1`, email)
	user := &models.Usuario{}
	var passwordHash string
	if err := row.Scan(&user.ID, &user.Nombre, &user.Email, &passwordHash, &user.Rol); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	user.Password = passwordHash
	return user, nil
}

func (r *UsuarioRepo) GetByID(id int) (*models.Usuario, error) {
	row := r.db.QueryRow(`SELECT id, nombre, email, rol FROM usuarios WHERE id = $1`, id)
	user := &models.Usuario{}
	if err := row.Scan(&user.ID, &user.Nombre, &user.Email, &user.Rol); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return user, nil
}

func (r *UsuarioRepo) Create(user *models.Usuario) error {
	hash := hashPassword(user.Password)
	query := `INSERT INTO usuarios (nombre, email, password_hash, rol) VALUES ($1, $2, $3, $4) RETURNING id`
	return r.db.QueryRow(query, user.Nombre, user.Email, hash, user.Rol).Scan(&user.ID)
}

func (r *UsuarioRepo) GetAll() ([]models.Usuario, error) {
	rows, err := r.db.Query(`SELECT id, nombre, email, rol FROM usuarios ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.Usuario
	for rows.Next() {
		var u models.Usuario
		if err := rows.Scan(&u.ID, &u.Nombre, &u.Email, &u.Rol); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *UsuarioRepo) Authenticate(email, password string) (*models.Usuario, error) {
	user, err := r.GetByEmail(email)
	if err != nil || user == nil {
		return nil, err
	}
	if user.Password != hashPassword(password) {
		return nil, nil
	}
	return user, nil
}

func (r *UsuarioRepo) UpdateRol(id int, rol string) error {
	_, err := r.db.Exec(`UPDATE usuarios SET rol = $1 WHERE id = $2`, rol, id)
	return err
}

func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}
