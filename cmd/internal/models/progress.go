package models

type Progress struct {
	UserID    string `json:"user_id"`
	BookID    string `json:"book_id"`
	Status    string `json:"status"` //backlog, inProgress, completed, abandoned
	UpdatedAt string `json:"updated_at"`
}
