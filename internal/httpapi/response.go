package httpapi

import "net/http"

func unsupportedMethod(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, map[string]string{"error": "method is not allowed"})
}
