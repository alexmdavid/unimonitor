package handlers

import (
	"errors"
	"net/url"
	"path"
	"strconv"
	"strings"
)

// ParseIDFromPath extrae el ID numérico de una ruta con prefijo conocido.
func ParseIDFromPath(requestPath, prefix string) (int, error) {
	trimmed := strings.TrimPrefix(requestPath, prefix)
	trimmed = strings.TrimSuffix(trimmed, "/")
	segments := strings.Split(trimmed, "/")
	if len(segments) == 0 || segments[0] == "" {
		return 0, errors.New("id inválido")
	}
	return strconv.Atoi(segments[0])
}

// LastSegment devuelve el último segmento limpio de una ruta.
func LastSegment(requestPath string) string {
	return path.Base(requestPath)
}

// CleanPath normaliza rutas para comparar prefijos.
func CleanPath(requestPath string) string {
	p, _ := url.PathUnescape(requestPath)
	return path.Clean(p)
}
