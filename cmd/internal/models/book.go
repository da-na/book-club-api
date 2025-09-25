package models

type Book struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Author        string `json:"author"`
	RecommendedBy string `json:"recommended_by"`
	CreatedAt     string `json:"created_at"`
}
