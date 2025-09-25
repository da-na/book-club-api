package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/da-na/book-club-api/internal/db"
	"github.com/da-na/book-club-api/internal/handlers"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	loadEnv() // Load environment variables from .env file
	db.InitDB()
	db.Migrate() // optional

	r := mux.NewRouter()

	// Book routes
	r.HandleFunc("/books", handlers.GetBooks).Methods("GET")
	r.HandleFunc("/books", handlers.CreateBook).Methods("POST")
	r.HandleFunc("/books/{id}", handlers.GetBook).Methods("GET")
	r.HandleFunc("/books/{id}", handlers.UpdateBook).Methods("PUT")

	// Progress routes
	r.HandleFunc("/progress", handlers.UpdateProgress).Methods("POST")
	r.HandleFunc("/progress/{userID}", handlers.GetProgress).Methods("GET")

	// Meeting routes
	r.HandleFunc("/meetings", handlers.GetMeetings).Methods("GET")
	r.HandleFunc("/meetings", handlers.CreateMeeting).Methods("POST")
	r.HandleFunc("/meetings/{id}/notes", handlers.UpdateMeetingNotes).Methods("PUT")

	fmt.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func loadEnv() {
	// Load environment variables from .env file for local development
	// In production, use actual environment variables

	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file")
	}
}
