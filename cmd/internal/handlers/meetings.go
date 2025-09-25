package handlers

import "net/http"

// CreateMeeting handles POST /meetings
func CreateMeeting(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("CreateMeeting endpoint"))
}

// GetMeetings handles GET /meetings
func GetMeetings(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("GetMeetings endpoint"))
}

// UpdateMeetingNotes handles PUT /meetings/{id}/notes
func UpdateMeetingNotes(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("UpdateMeetingNotes endpoint"))
}
