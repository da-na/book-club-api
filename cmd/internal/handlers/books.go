package handlers

import (
	"net/http"
)

// CreateBook handles POST /books
func CreateBook(w http.ResponseWriter, r *http.Request) {
	// TODO: parse request, validate, save to DB
	w.Write([]byte("CreateBook endpoint"))
}

// GetBooks handles GET /books
func GetBooks(w http.ResponseWriter, r *http.Request) {
	// TODO: fetch all books from DB
	w.Write([]byte("GetBooks endpoint"))
}

// GetBook handles GET /books/{id}
func GetBook(w http.ResponseWriter, r *http.Request) {
	// TODO: fetch book by ID from DB
	w.Write([]byte("GetBook endpoint"))
}

// UpdateBook handles PUT /books/{id}
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	// TODO: update book info/status
	w.Write([]byte("UpdateBook endpoint"))
}
