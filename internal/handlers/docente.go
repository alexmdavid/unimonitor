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

type DocenteHandler struct {
	tmpl           *template.Template
	plazaRepo      *repository.PlazaRepo
	postRepo       *repository.PostulacionRepo
	notifRepo      *repository.NotificacionRepo
	userRepo       *repository.UsuarioRepo
	asignacionRepo *repository.AsignacionRepo
}

func NewDocenteHandler(tmpl *template.Template, plazaRepo *repository.PlazaRepo, postRepo *repository.PostulacionRepo, notifRepo *repository.NotificacionRepo, userRepo *repository.UsuarioRepo, asignacionRepo *repository.AsignacionRepo) *DocenteHandler {
	return &DocenteHandler{tmpl: tmpl, plazaRepo: plazaRepo, postRepo: postRepo, notifRepo: notifRepo, userRepo: userRepo, asignacionRepo: asignacionRepo}
}

func (h *DocenteHandler) GestionPlazas(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromSession(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	plazas, err := h.plazaRepo.GetByDocente(user.ID)
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	auth.RenderTemplate(w, r, h.tmpl, "plazas.html", map[string]interface{}{"User": user, "Plazas": plazas, "Title": "Mis plazas", "Role": "docente"})
}

func (h *DocenteHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromSession(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	plazas, err := h.plazaRepo.GetByDocente(user.ID)
	if err != nil {
		plazas = []models.Plaza{}
	}
	
	pendientes := 0
	aprobadas := 0
	postulantes := 0
	for _, p := range plazas {
		if p.Estado == "pendiente" {
			pendientes++
		} else if p.Estado == "publicada" || p.Estado == "aprobada" {
			aprobadas++
		}
		postulantes += p.Postulantes
	}
	
	auth.RenderTemplate(w, r, h.tmpl, "dashboard_docente.html", map[string]interface{}{
		"Title": "Dashboard",
		"Pendientes": pendientes,
		"Aprobadas": aprobadas,
		"Postulantes": postulantes,
	})
}

func (h *DocenteHandler) NuevaPlaza(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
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
	fechaCierre, err := time.Parse("2006-01-02", r.FormValue("fecha_cierre"))
	if err != nil {
		auth.SetFlash(w, r, "danger", "Fecha de cierre inválida")
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	plaza := &models.Plaza{
		DocenteID:        user.ID,
		Asignatura:       strings.TrimSpace(r.FormValue("asignatura")),
		CodigoAsignatura: strings.TrimSpace(r.FormValue("codigo_asignatura")),
		PeriodoAcademico: strings.TrimSpace(r.FormValue("periodo_academico")),
		NumPlazas:        1,
		Justificacion:    strings.TrimSpace(r.FormValue("justificacion")),
		Requisitos:       strings.TrimSpace(r.FormValue("requisitos")),
		Modalidad:        strings.TrimSpace(r.FormValue("modalidad")),
		Horario:          strings.TrimSpace(r.FormValue("horario")),
		FechaCierre:      fechaCierre,
	}
	if plaza.Asignatura == "" || plaza.PeriodoAcademico == "" {
		auth.SetFlash(w, r, "danger", "Asignatura y periodo académico son obligatorios")
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	if err := h.plazaRepo.Create(plaza); err != nil {
		auth.SetFlash(w, r, "danger", "No se pudo crear la plaza")
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	auth.SetFlash(w, r, "success", "Plaza creada y enviada para revisión")
	http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
}

func (h *DocenteHandler) PlazaPostulantes(w http.ResponseWriter, r *http.Request) {
	cleanPath := CleanPath(r.URL.Path)
	if strings.HasSuffix(cleanPath, "/seleccionar") {
		h.handleSeleccionar(w, r)
		return
	}
	if strings.Contains(cleanPath, "/postulantes") {
		h.handlePostulantes(w, r)
		return
	}
	http.NotFound(w, r)
}

func (h *DocenteHandler) handlePostulantes(w http.ResponseWriter, r *http.Request) {
	id, err := ParseIDFromPath(r.URL.Path, "/docente/plazas/")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	plaza, err := h.plazaRepo.GetByID(id)
	if err != nil || plaza == nil {
		http.Error(w, "Plaza no encontrada", http.StatusNotFound)
		return
	}
	postulaciones, err := h.postRepo.GetByPlaza(id)
	if err != nil {
		http.Error(w, "Error interno", http.StatusInternalServerError)
		return
	}
	auth.RenderTemplate(w, r, h.tmpl, "postulaciones.html", map[string]interface{}{"Plaza": plaza, "Postulaciones": postulaciones, "Title": "Postulantes"})
}

func (h *DocenteHandler) handleSeleccionar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	if !auth.ValidateCSRFToken(r) {
		http.Error(w, "Token CSRF inválido", http.StatusBadRequest)
		return
	}
	
	plazaID, err := ParseIDFromPath(r.URL.Path, "/docente/plazas/")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	
	postulacionID, err := strconv.Atoi(r.FormValue("postulacion_id"))
	if err != nil || postulacionID <= 0 {
		auth.SetFlash(w, r, "danger", "Postulación inválida")
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	
	// Obtener postulación
	postulacion, err := h.postRepo.GetByID(postulacionID)
	if err != nil || postulacion == nil {
		auth.SetFlash(w, r, "danger", "Postulación no encontrada")
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	
	// Marcar esta postulación como aceptada
	if err := h.postRepo.UpdateEstado(postulacionID, "aceptada"); err != nil {
		auth.SetFlash(w, r, "danger", "Error al actualizar postulación")
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	
	// Rechazar todas las otras postulaciones de esta plaza
	if err := h.postRepo.RejectByPlaza(plazaID); err != nil {
		auth.SetFlash(w, r, "danger", "Error al procesar otras postulaciones")
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	
	// Cambiar rol del estudiante a "monitor"
	if err := h.userRepo.UpdateRol(postulacion.EstudianteID, "monitor"); err != nil {
		auth.SetFlash(w, r, "danger", "Error al actualizar rol del estudiante")
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	
	// Crear asignación monitor-plaza
	asignacion := &models.Asignacion{
		PlazaID:   plazaID,
		MonitorID: postulacion.EstudianteID,
	}
	if err := h.asignacionRepo.Create(asignacion); err != nil {
		auth.SetFlash(w, r, "danger", "Error al crear asignación")
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	
	// Cerrar la plaza
	if err := h.plazaRepo.UpdateEstado(plazaID, "cerrada", ""); err != nil {
		auth.SetFlash(w, r, "danger", "Error al cerrar plaza")
		http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
		return
	}
	
	// Crear notificaciones
	estudianteAceptado, _ := h.userRepo.GetByID(postulacion.EstudianteID)
	if estudianteAceptado != nil {
		h.notifRepo.Create(&models.Notificacion{
			UsuarioID: estudianteAceptado.ID,
			Tipo:      "postulacion_aceptada",
			Titulo:    "¡Felicitaciones! Has sido seleccionado como monitor",
			Mensaje:   "Has sido seleccionado como monitor para una plaza. Ya puedes recibir solicitudes de sesiones.",
		})
	}
	
	// Notificar a postulantes rechazados (solo otros)
	postulaciones, _ := h.postRepo.GetByPlaza(plazaID)
	for _, post := range postulaciones {
		if post.EstudianteID != postulacion.EstudianteID && post.Estado == "rechazada" {
			h.notifRepo.Create(&models.Notificacion{
				UsuarioID: post.EstudianteID,
				Tipo:      "postulacion_rechazada",
				Titulo:    "Resultado de tu postulación",
				Mensaje:   "Lamentablemente, no fuiste seleccionado como monitor. ¡Sigue intentando!",
			})
		}
	}
	
	auth.SetFlash(w, r, "success", "Monitor seleccionado correctamente")
	http.Redirect(w, r, "/docente/plazas", http.StatusSeeOther)
}

func (h *DocenteHandler) Calendario(w http.ResponseWriter, r *http.Request) {
	auth.RenderTemplate(w, r, h.tmpl, "calendario.html", map[string]interface{}{"Title": "Calendario"})
}

func (h *DocenteHandler) Notificaciones(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromSession(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	notificaciones, err := h.notifRepo.GetByUsuario(user.ID)
	if err != nil {
		notificaciones = []models.Notificacion{}
	}
	auth.RenderTemplate(w, r, h.tmpl, "notificaciones.html", map[string]interface{}{"Title": "Notificaciones", "Notificaciones": notificaciones})
}
