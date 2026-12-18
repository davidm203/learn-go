package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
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

func timeHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now().Format("15:04:05")
	fmt.Fprintf(w, "<p>The server says it is now <strong>%s</strong>.</p>", now)
}

func greetHandler(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		fmt.Fprint(w, `<p class="error">Please type your name first.</p>`)
		return
	}

	fmt.Fprintf(w, "<p>Nice to meet you, <strong>%s</strong>!</p>", template.HTMLEscapeString(name))
}

func main() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/time", timeHandler)
	http.HandleFunc("POST /greet", greetHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	addr := "localhost:8080"
	log.Printf("Listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
