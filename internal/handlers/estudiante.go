package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/unimonitor/internal/auth"
	"github.com/unimonitor/internal/models"
	"github.com/unimonitor/internal/repository"
)

type EstudianteHandler struct {
	tmpl       *template.Template
	plazaRepo  *repository.PlazaRepo
	postRepo   *repository.PostulacionRepo
	sesionRepo *repository.SesionRepo
}

func NewEstudianteHandler(tmpl *template.Template, plazaRepo *repository.PlazaRepo, postRepo *repository.PostulacionRepo, sesionRepo *repository.SesionRepo) *EstudianteHandler {
	return &EstudianteHandler{tmpl: tmpl, plazaRepo: plazaRepo, postRepo: postRepo, sesionRepo: sesionRepo}
}

func (h *EstudianteHandler) ListarPlazas(w http.ResponseWriter, r *http.Request) {
	plazas, err := h.plazaRepo.GetAllPublicas()
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	auth.RenderTemplate(w, r, h.tmpl, "plazas.html", map[string]interface{}{"Plazas": plazas, "Title": "Plazas disponibles", "Role": "estudiante"})
}

func (h *EstudianteHandler) PostularPlaza(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/estudiante/plazas", http.StatusSeeOther)
		return
	}
	if !auth.ValidateCSRFToken(r) {
		http.Error(w, "Token CSRF inválido", http.StatusBadRequest)
		return
	}
	user := auth.GetUserFromSession(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	id, err := ParseIDFromPath(r.URL.Path, "/estudiante/plazas/")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	existing, err := h.postRepo.GetByPlazaAndEstudiante(id, user.ID)
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	if existing != nil {
		auth.SetFlash(w, r, "warning", "Ya te has postulado a esta plaza")
		http.Redirect(w, r, "/estudiante/plazas", http.StatusSeeOther)
		return
	}
	post := &models.Postulacion{
		PlazaID:       id,
		EstudianteID:  user.ID,
		Observaciones: strings.TrimSpace(r.FormValue("observaciones")),
	}
	if err := h.postRepo.Create(post); err != nil {
		auth.SetFlash(w, r, "danger", "No se pudo enviar la postulación")
		http.Redirect(w, r, "/estudiante/plazas", http.StatusSeeOther)
		return
	}
	auth.SetFlash(w, r, "success", "Postulación enviada correctamente")
	http.Redirect(w, r, "/estudiante/postulaciones", http.StatusSeeOther)
}

func (h *EstudianteHandler) MisPostulaciones(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromSession(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	postulaciones, err := h.postRepo.GetByEstudiante(user.ID)
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	auth.RenderTemplate(w, r, h.tmpl, "postulaciones.html", map[string]interface{}{"Postulaciones": postulaciones, "Title": "Mis postulaciones"})
}

func (h *EstudianteHandler) SolicitarSesion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/estudiante/postulaciones", http.StatusSeeOther)
		return
	}
	if !auth.ValidateCSRFToken(r) {
		http.Error(w, "Token CSRF inválido", http.StatusBadRequest)
		return
	}
	user := auth.GetUserFromSession(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	asignacionID, err := strconv.Atoi(r.FormValue("asignacion_id"))
	if err != nil || asignacionID <= 0 {
		auth.SetFlash(w, r, "danger", "Asignación inválida")
		http.Redirect(w, r, "/estudiante/postulaciones", http.StatusSeeOther)
		return
	}
	fecha, err := time.Parse("2006-01-02T15:04", r.FormValue("fecha_propuesta"))
	if err != nil {
		auth.SetFlash(w, r, "danger", "Fecha propuesta inválida")
		http.Redirect(w, r, "/estudiante/postulaciones", http.StatusSeeOther)
		return
	}
	sesion := &models.Sesion{
		AsignacionID:   asignacionID,
		SolicitanteID:  user.ID,
		Tema:           strings.TrimSpace(r.FormValue("tema")),
		Descripcion:    strings.TrimSpace(r.FormValue("descripcion")),
		FechaPropuesta: fecha,
		Modalidad:      strings.TrimSpace(r.FormValue("modalidad")),
		Prioridad:      strings.TrimSpace(r.FormValue("prioridad")),
	}
	if sesion.Tema == "" {
		auth.SetFlash(w, r, "danger", "El tema es obligatorio")
		http.Redirect(w, r, "/estudiante/postulaciones", http.StatusSeeOther)
		return
	}
	if err := h.sesionRepo.Create(sesion); err != nil {
		auth.SetFlash(w, r, "danger", "No se pudo solicitar la sesión")
		http.Redirect(w, r, "/estudiante/postulaciones", http.StatusSeeOther)
		return
	}
	auth.SetFlash(w, r, "success", "Solicitud de sesión enviada")
	http.Redirect(w, r, "/estudiante/postulaciones", http.StatusSeeOther)
}

func (h *EstudianteHandler) Notificaciones(w http.ResponseWriter, r *http.Request) {
	auth.RenderTemplate(w, r, h.tmpl, "notificaciones.html", map[string]interface{}{"Title": "Notificaciones"})
}
