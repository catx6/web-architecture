package handlers

import (
	"html/template"
	"net/http"
)


func Registration(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/reg.html")
	if err != nil {http.Error(w, "Template err", 500)}
	tmpl.Execute(w, nil)
}
