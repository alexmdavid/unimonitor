package auth

import (
	"crypto/rand"
	"encoding/base64"
	"html/template"
	"log"
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/unimonitor/internal/models"
)

var store *sessions.CookieStore

// InitializeStore configures the cookie session store.
func InitializeStore(key []byte) {
	store = sessions.NewCookieStore(key)
	store.Options = &sessions.Options{
		Path:     "/",
		HttpOnly: true,
		MaxAge:   3600 * 8,
	}
}

func getSession(r *http.Request) (*sessions.Session, error) {
	return store.Get(r, "session")
}

// RequireAuth validates that a user is authenticated.
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := getSession(r)
		if err != nil {
			http.Error(w, "Error interno", http.StatusInternalServerError)
			return
		}
		userID, ok := session.Values["user_id"].(int)
		if !ok || userID == 0 {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		next.ServeHTTP(w, r)
	}
}

// RequireRol valida el rol del usuario en la sesión.
func RequireRol(rol string, next http.HandlerFunc) http.HandlerFunc {
	return RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		user := GetUserFromSession(r)
		if user == nil || user.Rol != rol {
			http.Error(w, "Acceso denegado", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// GetUserFromSession obtiene el usuario almacenado en sesión.
func GetUserFromSession(r *http.Request) *models.Usuario {
	session, err := getSession(r)
	if err != nil {
		return nil
	}
	id, _ := session.Values["user_id"].(int)
	name, _ := session.Values["nombre"].(string)
	email, _ := session.Values["email"].(string)
	rol, _ := session.Values["rol"].(string)
	if id == 0 {
		return nil
	}
	return &models.Usuario{
		ID:     id,
		Nombre: name,
		Email:  email,
		Rol:    rol,
	}
}

// SetUserSession guarda datos básicos del usuario en sesión.
func SetUserSession(w http.ResponseWriter, r *http.Request, user *models.Usuario) error {
	session, err := getSession(r)
	if err != nil {
		return err
	}
	session.Values["user_id"] = user.ID
	session.Values["nombre"] = user.Nombre
	session.Values["email"] = user.Email
	session.Values["rol"] = user.Rol
	return session.Save(r, w)
}

// ClearSession elimina la sesión actual.
func ClearSession(w http.ResponseWriter, r *http.Request) error {
	session, err := getSession(r)
	if err != nil {
		return err
	}
	session.Options.MaxAge = -1
	return session.Save(r, w)
}

// SetFlash message for next request.
func SetFlash(w http.ResponseWriter, r *http.Request, kind, message string) {
	session, err := getSession(r)
	if err != nil {
		log.Printf("error flash: %v", err)
		return
	}
	session.Values["flash_kind"] = kind
	session.Values["flash_message"] = message
	_ = session.Save(r, w)
}

// GetFlash retrieves flash message once.
func GetFlash(w http.ResponseWriter, r *http.Request) map[string]string {
	session, err := getSession(r)
	if err != nil {
		return nil
	}
	kind, _ := session.Values["flash_kind"].(string)
	message, _ := session.Values["flash_message"].(string)
	if kind == "" && message == "" {
		return nil
	}
	delete(session.Values, "flash_kind")
	delete(session.Values, "flash_message")
	_ = session.Save(r, w)
	return map[string]string{"Kind": kind, "Message": message}
}

// GetCSRFToken returns or creates a CSRF token for the current session.
func GetCSRFToken(w http.ResponseWriter, r *http.Request) string {
	session, err := getSession(r)
	if err != nil {
		return ""
	}
	token, _ := session.Values["csrf_token"].(string)
	if token == "" {
		b := make([]byte, 32)
		_, err := rand.Read(b)
		if err != nil {
			return ""
		}
		token = base64.RawURLEncoding.EncodeToString(b)
		session.Values["csrf_token"] = token
		_ = session.Save(r, w)
	}
	return token
}

// ValidateCSRFToken verifies the CSRF token from the request.
func ValidateCSRFToken(r *http.Request) bool {
	session, err := getSession(r)
	if err != nil {
		return false
	}
	stored, _ := session.Values["csrf_token"].(string)
	received := r.FormValue("csrf_token")
	return stored != "" && received != "" && stored == received
}

// RenderTemplate executes a template with standard context values.
func RenderTemplate(w http.ResponseWriter, r *http.Request, tmpl *template.Template, name string, data map[string]interface{}) {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["User"] = GetUserFromSession(r)
	data["Flash"] = GetFlash(w, r)
	data["CSRFToken"] = GetCSRFToken(w, r)
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("error render template %s: %v", name, err)
		http.Error(w, "Error interno", http.StatusInternalServerError)
	}
}
