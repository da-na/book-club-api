package models

type Meeting struct {
	ID        string `json:"id"`
	BookID    string `json:"book_id"`
	Date      string `json:"date"`
	Notes     string `json:"notes"`
	CreatedAt string `json:"created_at"`
}
