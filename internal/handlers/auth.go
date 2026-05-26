package handlers

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/unimonitor/internal/auth"
	"github.com/unimonitor/internal/models"
	"github.com/unimonitor/internal/repository"
)

type AuthHandler struct {
	tmpl     *template.Template
	userRepo *repository.UsuarioRepo
}

func NewAuthHandler(tmpl *template.Template, userRepo *repository.UsuarioRepo) *AuthHandler {
	return &AuthHandler{tmpl: tmpl, userRepo: userRepo}
}

func (h *AuthHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromSession(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	switch user.Rol {
	case "docente":
		http.Redirect(w, r, "/docente/plazas", http.StatusFound)
	case "estudiante":
		http.Redirect(w, r, "/estudiante/plazas", http.StatusFound)
	case "monitor":
		http.Redirect(w, r, "/monitor/sesiones", http.StatusFound)
	case "admin":
		http.Redirect(w, r, "/admin/dashboard", http.StatusFound)
	default:
		http.Error(w, "Acceso denegado", http.StatusForbidden)
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		auth.RenderTemplate(w, r, h.tmpl, "login.html", map[string]interface{}{"Title": "Iniciar sesión"})
		return
	}
	if r.Method == http.MethodPost {
		if !auth.ValidateCSRFToken(r) {
			http.Error(w, "Token CSRF inválido", http.StatusBadRequest)
			return
		}
		email := strings.TrimSpace(r.FormValue("email"))
		password := strings.TrimSpace(r.FormValue("password"))
		if email == "" || password == "" {
			auth.SetFlash(w, r, "danger", "Email y contraseña son obligatorios")
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		user, err := h.userRepo.Authenticate(email, password)
		if err != nil {
			http.Error(w, "Error interno", http.StatusInternalServerError)
			return
		}
		if user == nil {
			auth.SetFlash(w, r, "danger", "Credenciales inválidas")
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if err := auth.SetUserSession(w, r, user); err != nil {
			http.Error(w, "Error interno", http.StatusInternalServerError)
			return
		}
		auth.SetFlash(w, r, "success", "Bienvenido, "+user.Nombre)
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		auth.RenderTemplate(w, r, h.tmpl, "login.html", map[string]interface{}{"Title": "Registrarse", "ShowRegister": true})
		return
	}
	if r.Method == http.MethodPost {
		if !auth.ValidateCSRFToken(r) {
			http.Error(w, "Token CSRF inválido", http.StatusBadRequest)
			return
		}
		nombre := strings.TrimSpace(r.FormValue("nombre"))
		email := strings.TrimSpace(r.FormValue("email"))
		password := strings.TrimSpace(r.FormValue("password"))
		if nombre == "" || email == "" || password == "" {
			auth.SetFlash(w, r, "danger", "Todos los campos son obligatorios")
			http.Redirect(w, r, "/register", http.StatusSeeOther)
			return
		}
		existing, err := h.userRepo.GetByEmail(email)
		if err != nil {
			auth.SetFlash(w, r, "danger", "No se pudo validar el email: "+err.Error())
			http.Redirect(w, r, "/register", http.StatusSeeOther)
			return
		}
		if existing != nil {
			auth.SetFlash(w, r, "danger", "El email ya está registrado")
			http.Redirect(w, r, "/register", http.StatusSeeOther)
			return
		}
		user := &models.Usuario{Nombre: nombre, Email: email, Password: password, Rol: "estudiante"}
		if err := h.userRepo.Create(user); err != nil {
			auth.SetFlash(w, r, "danger", "No se pudo crear la cuenta: "+err.Error())
			http.Redirect(w, r, "/register", http.StatusSeeOther)
			return
		}
		auth.SetFlash(w, r, "success", "Registro exitoso. Inicia sesión.")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	if err := auth.ClearSession(w, r); err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	auth.SetFlash(w, r, "success", "Has cerrado sesión")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
