package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

type page struct {
	Title string
	Path  string
	Now   string
}

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func indexHandler(w http.ResponseWriter, r *http.Request) {
	data := page{
		Title: "David says hello from Go again!",
		Path:  r.URL.Path,
		Now:   time.Now().Format("Mon Jan 2 15:04:05 2006"),
	}

	err := tmpl.Execute(w, data)
	if err != nil {
		log.Printf("template error: %v", err)
	}
}

func main() {
	http.HandleFunc("/", indexHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	addr := "localhost:8080"
	log.Printf("Listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
