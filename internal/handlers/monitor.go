package handlers

import (
	"html/template"
	"net/http"
	"strings"

	"github.com/unimonitor/internal/auth"
	"github.com/unimonitor/internal/repository"
)

type MonitorHandler struct {
	tmpl       *template.Template
	sesionRepo *repository.SesionRepo
}

func NewMonitorHandler(tmpl *template.Template, sesionRepo *repository.SesionRepo) *MonitorHandler {
	return &MonitorHandler{tmpl: tmpl, sesionRepo: sesionRepo}
}

func (h *MonitorHandler) ListarSesiones(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromSession(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	sesiones, err := h.sesionRepo.GetByMonitor(user.ID)
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	auth.RenderTemplate(w, r, h.tmpl, "sesiones.html", map[string]interface{}{"Sesiones": sesiones, "Title": "Sesiones asignadas"})
}

func (h *MonitorHandler) ActualizarSesion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/monitor/sesiones", http.StatusSeeOther)
		return
	}
	if !auth.ValidateCSRFToken(r) {
		http.Error(w, "Token CSRF inválido", http.StatusBadRequest)
		return
	}
	id, err := ParseIDFromPath(r.URL.Path, "/monitor/sesiones/")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var estado string
	if strings.HasSuffix(r.URL.Path, "/aceptar") {
		estado = "confirmada"
	} else if strings.HasSuffix(r.URL.Path, "/rechazar") {
		estado = "rechazada"
	} else {
		http.NotFound(w, r)
		return
	}
	if err := h.sesionRepo.UpdateEstado(id, estado); err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	auth.SetFlash(w, r, "success", "Estado de sesión actualizado")
	http.Redirect(w, r, "/monitor/sesiones", http.StatusSeeOther)
}

func (h *MonitorHandler) Calendario(w http.ResponseWriter, r *http.Request) {
	auth.RenderTemplate(w, r, h.tmpl, "calendario.html", map[string]interface{}{"Title": "Calendario"})
}

func (h *MonitorHandler) Notificaciones(w http.ResponseWriter, r *http.Request) {
	auth.RenderTemplate(w, r, h.tmpl, "notificaciones.html", map[string]interface{}{"Title": "Notificaciones"})
}
