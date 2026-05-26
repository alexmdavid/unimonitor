package handlers

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/unimonitor/internal/auth"
	"github.com/unimonitor/internal/models"
	"github.com/unimonitor/internal/repository"
)

type AdminHandler struct {
	tmpl      *template.Template
	plazaRepo *repository.PlazaRepo
	userRepo  *repository.UsuarioRepo
	notifRepo *repository.NotificacionRepo
}

func NewAdminHandler(tmpl *template.Template, plazaRepo *repository.PlazaRepo, userRepo *repository.UsuarioRepo, notifRepo *repository.NotificacionRepo) *AdminHandler {
	return &AdminHandler{tmpl: tmpl, plazaRepo: plazaRepo, userRepo: userRepo, notifRepo: notifRepo}
}

func (h *AdminHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	plazas, err := h.plazaRepo.GetAdminList()
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}

	stats := map[string]int{
		"Total":      len(plazas),
		"Pendientes": 0,
		"Aprobadas":  0,
		"Rechazadas": 0,
		"Publicadas": 0,
	}

	for _, plaza := range plazas {
		switch plaza.Estado {
		case "pendiente":
			stats["Pendientes"]++
		case "aprobada":
			stats["Aprobadas"]++
		case "rechazada":
			stats["Rechazadas"]++
		case "publicada":
			stats["Publicadas"]++
		}
	}

	auth.RenderTemplate(w, r, h.tmpl, "dashboard_admin.html", map[string]interface{}{
		"Title":       "Panel Administrativo",
		"Plazas":      plazas,
		"Role":        "admin",
		"Total":       stats["Total"],
		"Pendientes":  stats["Pendientes"],
		"Aprobadas":   stats["Aprobadas"],
		"Rechazadas":  stats["Rechazadas"],
		"Publicadas":  stats["Publicadas"],
		"InfoMessage": "Las plazas son creadas por docentes. El rol administrativo revisa, aprueba o rechaza las solicitudes.",
	})
}

func (h *AdminHandler) Usuarios(w http.ResponseWriter, r *http.Request) {
	users, err := h.userRepo.GetAll()
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	auth.RenderTemplate(w, r, h.tmpl, "admin_users.html", map[string]interface{}{"Title": "Gestión de usuarios", "Users": users, "Role": "admin"})
}

func (h *AdminHandler) CrearUsuario(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin/usuarios", http.StatusSeeOther)
		return
	}
	if !auth.ValidateCSRFToken(r) {
		http.Error(w, "Token CSRF inválido", http.StatusBadRequest)
		return
	}

	nombre := strings.TrimSpace(r.FormValue("nombre"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := strings.TrimSpace(r.FormValue("password"))
	rol := strings.TrimSpace(r.FormValue("rol"))

	if nombre == "" || email == "" || password == "" || rol == "" {
		auth.SetFlash(w, r, "danger", "Todos los campos son obligatorios")
		http.Redirect(w, r, "/admin/usuarios", http.StatusSeeOther)
		return
	}

	existing, err := h.userRepo.GetByEmail(email)
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	if existing != nil {
		auth.SetFlash(w, r, "danger", "Ya existe un usuario con ese email")
		http.Redirect(w, r, "/admin/usuarios", http.StatusSeeOther)
		return
	}

	user := &models.Usuario{Nombre: nombre, Email: email, Password: password, Rol: rol}
	if err := h.userRepo.Create(user); err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	auth.SetFlash(w, r, "success", "Usuario creado correctamente")
	http.Redirect(w, r, "/admin/usuarios", http.StatusSeeOther)
}

func (h *AdminHandler) ListarPlazas(w http.ResponseWriter, r *http.Request) {
	plazas, err := h.plazaRepo.GetAdminList()
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	auth.RenderTemplate(w, r, h.tmpl, "plazas.html", map[string]interface{}{"Title": "Aprobación de plazas", "Plazas": plazas, "Role": "admin"})
}

func (h *AdminHandler) ActualizarPlaza(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin/plazas", http.StatusSeeOther)
		return
	}
	if !auth.ValidateCSRFToken(r) {
		http.Error(w, "Token CSRF inválido", http.StatusBadRequest)
		return
	}
	id, err := ParseIDFromPath(r.URL.Path, "/admin/plazas/")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var estado string
	var tipoNotif string
	var titulo string
	var mensaje string
	
	if strings.HasSuffix(r.URL.Path, "/aprobar") {
		estado = "publicada"
		tipoNotif = "plaza_aprobada"
		titulo = "Tu plaza ha sido aprobada"
		mensaje = "La plaza que solicitaste ha sido aprobada y es ahora visible para los estudiantes."
	} else if strings.HasSuffix(r.URL.Path, "/rechazar") {
		estado = "rechazada"
		tipoNotif = "plaza_rechazada"
		titulo = "Tu plaza ha sido rechazada"
		motivo := strings.TrimSpace(r.FormValue("motivo"))
		if motivo == "" {
			motivo = "Rechazada por administración"
		}
		mensaje = "Tu plaza fue rechazada. Motivo: " + motivo
	} else {
		http.NotFound(w, r)
		return
	}
	
	motivo := strings.TrimSpace(r.FormValue("motivo"))
	if err := h.plazaRepo.UpdateEstado(id, estado, motivo); err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	
	// Obtener plaza para saber quién es el docente
	plaza, err := h.plazaRepo.GetByID(id)
	if err != nil || plaza == nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	
	// Crear notificación al docente
	h.notifRepo.Create(&models.Notificacion{
		UsuarioID: plaza.DocenteID,
		Tipo:      tipoNotif,
		Titulo:    titulo,
		Mensaje:   mensaje,
	})
	
	auth.SetFlash(w, r, "success", "Estado de plaza actualizado")
	http.Redirect(w, r, "/admin/plazas", http.StatusSeeOther)
}
