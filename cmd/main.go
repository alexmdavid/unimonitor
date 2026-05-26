package main

import (
	"html/template"
	"log"
	"net/http"
	"os"

	"github.com/unimonitor/internal/auth"
	"github.com/unimonitor/internal/db"
	"github.com/unimonitor/internal/handlers"
	"github.com/unimonitor/internal/repository"

	_ "github.com/lib/pq"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgresql://neondb_owner:npg_dpzewYT16MGC@ep-falling-bread-aqejt3n0-pooler.c-8.us-east-1.aws.neon.tech/neondb?sslmode=require&channel_binding=require"
	}

	dbConn, err := db.Connect(databaseURL)
	if err != nil {
		log.Fatalf("no se pudo conectar a la base de datos: %v", err)
	}
	defer dbConn.Close()

	if err := db.RunMigrations(dbConn); err != nil {
		log.Fatalf("no se pudo inicializar la base de datos: %v", err)
	}

	if err := db.SeedAdmin(dbConn); err != nil {
		log.Fatalf("no se pudo sembrar el admin: %v", err)
	}

	tmpl := template.Must(template.ParseGlob("web/templates/*.html"))

	auth.InitializeStore([]byte("very-secret-key-must-be-32-bytes!"))

	userRepo := repository.NewUsuarioRepo(dbConn)
	plazaRepo := repository.NewPlazaRepo(dbConn)
	postRepo := repository.NewPostulacionRepo(dbConn)
	sesionRepo := repository.NewSesionRepo(dbConn)
	notifRepo := repository.NewNotificacionRepo(dbConn)
	asignacionRepo := repository.NewAsignacionRepo(dbConn)

	authHandler := handlers.NewAuthHandler(tmpl, userRepo)
	docenteHandler := handlers.NewDocenteHandler(tmpl, plazaRepo, postRepo, notifRepo, userRepo, asignacionRepo)
	estudianteHandler := handlers.NewEstudianteHandler(tmpl, plazaRepo, postRepo, sesionRepo)
	monitorHandler := handlers.NewMonitorHandler(tmpl, sesionRepo)
	adminHandler := handlers.NewAdminHandler(tmpl, plazaRepo, userRepo, notifRepo)

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	mux.HandleFunc("/", authHandler.Dashboard)

	mux.HandleFunc("/login", authHandler.Login)
	mux.HandleFunc("/logout", authHandler.Logout)
	mux.HandleFunc("/register", authHandler.Register)
	mux.HandleFunc("/dashboard", authHandler.Dashboard)

	mux.HandleFunc("/docente/plazas", auth.RequireRol("docente", docenteHandler.GestionPlazas))
	mux.HandleFunc("/docente/dashboard", auth.RequireRol("docente", docenteHandler.Dashboard))
	mux.HandleFunc("/docente/plazas/nueva", auth.RequireRol("docente", docenteHandler.NuevaPlaza))
	mux.HandleFunc("/docente/plazas/", auth.RequireRol("docente", docenteHandler.PlazaPostulantes))
	mux.HandleFunc("/docente/calendario", auth.RequireRol("docente", docenteHandler.Calendario))
	mux.HandleFunc("/docente/notificaciones", auth.RequireRol("docente", docenteHandler.Notificaciones))

	mux.HandleFunc("/estudiante/plazas", auth.RequireRol("estudiante", estudianteHandler.ListarPlazas))
	mux.HandleFunc("/estudiante/plazas/", auth.RequireRol("estudiante", estudianteHandler.PostularPlaza))
	mux.HandleFunc("/estudiante/postulaciones", auth.RequireRol("estudiante", estudianteHandler.MisPostulaciones))
	mux.HandleFunc("/estudiante/sesiones/solicitar", auth.RequireRol("estudiante", estudianteHandler.SolicitarSesion))
	mux.HandleFunc("/estudiante/notificaciones", auth.RequireRol("estudiante", estudianteHandler.Notificaciones))

	mux.HandleFunc("/monitor/sesiones", auth.RequireRol("monitor", monitorHandler.ListarSesiones))
	mux.HandleFunc("/monitor/sesiones/", auth.RequireRol("monitor", monitorHandler.ActualizarSesion))
	mux.HandleFunc("/monitor/calendario", auth.RequireRol("monitor", monitorHandler.Calendario))
	mux.HandleFunc("/monitor/notificaciones", auth.RequireRol("monitor", monitorHandler.Notificaciones))

	mux.HandleFunc("/admin/dashboard", auth.RequireRol("admin", adminHandler.Dashboard))
	mux.HandleFunc("/admin/plazas", auth.RequireRol("admin", adminHandler.ListarPlazas))
	mux.HandleFunc("/admin/plazas/", auth.RequireRol("admin", adminHandler.ActualizarPlaza))
	mux.HandleFunc("/admin/usuarios", auth.RequireRol("admin", adminHandler.Usuarios))
	mux.HandleFunc("/admin/usuarios/nuevo", auth.RequireRol("admin", adminHandler.CrearUsuario))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("Servidor iniciado en http://localhost:" + port)
	if err := http.ListenAndServe(":" + port, mux); err != nil {
		log.Fatalf("error en servidor: %v", err)
	}
}
