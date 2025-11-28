package handlers

import (
	"net/http"
	"html/template"
)

func HomePage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/home.html")
	if err != nil {http.Error(w, "Template Error", 500); return}
	tmpl.Execute(w, nil) 
}
