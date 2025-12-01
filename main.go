package main

import (
	"fmt"
	"g/database"
	"g/handlers"
	"net/http"
)

func main() {
	database.InitDB()
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	
	http.HandleFunc("/", handlers.HomePage)
	http.HandleFunc("/register", handlers.Registration)
	http.HandleFunc("/login", handlers.LogIn)

	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
