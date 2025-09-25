package handlers

import "net/http"

// UpdateProgress handles POST /progress
func UpdateProgress(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("UpdateProgress endpoint"))
}

// GetProgress handles GET /progress/{userID}
func GetProgress(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("GetProgress endpoint"))
}
