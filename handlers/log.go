package handlers

import (
	"html/template"
	"net/http"
	_ "github.com/lib/pq"
)

type LD struct {
	User string
	Pass string
}

func LogIn(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/log.html")
	if err != nil {http.Error(w, "Template err", 500)}
	data := LD{}
	if r.Method == http.MethodPost {
		r.ParseForm()
		data.User = r.FormValue("user")
		data.Pass = r.FormValue("pass")
	}
	
	
	tmpl.Execute(w, data)
	
}
