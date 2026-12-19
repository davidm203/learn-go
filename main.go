package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	_ "modernc.org/sqlite"
)

type testimonial struct {
	Name  string
	Quote string
}

type page struct {
	Title        string
	Path         string
	Now          string
	Names        []string
	Testimonials []testimonial
}

var testimonials = []testimonial{
	{Name: "Ana", Quote: "I learned more Go here in a week than in a month of reading."},
	{Name: "Ben", Quote: "The htmx examples finally made it click for me."},
	{Name: "Chloe", Quote: "Small steps, clear code. Exactly what I needed."},
}

func parsePage(file string) *template.Template {
	return template.Must(template.ParseFiles("templates/layout.html", "templates/"+file))
}

var indexTmpl = parsePage("index.html")
var testimonialsTmpl = parsePage("testimonials.html")
var videosTmpl = parsePage("videos.html")

func render(w http.ResponseWriter, tmpl *template.Template, data page) {
	err := tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		log.Printf("template error: %v", err)
	}
}

const maxNameLength = 50

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

var db *sql.DB

func openDB() {
	var err error
	db, err = sql.Open("sqlite", getenv("DB_PATH", "ssdata.db"))
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS names (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		created_at TEXT NOT NULL
	)`)
	if err != nil {
		log.Fatal(err)
	}
}

func saveName(name string) error {
	_, err := db.Exec("INSERT INTO names (name, created_at) VALUES (?, ?)", name, time.Now().Format(time.RFC3339))
	return err
}

func loadNames() ([]string, error) {
	rows, err := db.Query("SELECT name FROM names ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		err := rows.Scan(&name)
		if err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	names, err := loadNames()
	if err != nil {
		log.Printf("database error: %v", err)
	}

	data := page{
		Title: "David says hello from Go again!",
		Path:  r.URL.Path,
		Now:   time.Now().Format("Mon Jan 2 15:04:05 2006"),
		Names: names,
	}

	render(w, indexTmpl, data)
}

func testimonialsHandler(w http.ResponseWriter, r *http.Request) {
	data := page{
		Title:        "Testimonials",
		Testimonials: testimonials,
	}
	render(w, testimonialsTmpl, data)
}

func videosHandler(w http.ResponseWriter, r *http.Request) {
	render(w, videosTmpl, page{Title: "Videos"})
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now().Format("15:04:05")
	fmt.Fprintf(w, "<p>The server says it is now <strong>%s</strong>.</p>", now)
}

func greetHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	err := r.ParseForm()
	if err != nil {
		fmt.Fprint(w, `<p class="error">That was too much text.</p>`)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		fmt.Fprint(w, `<p class="error">Please type your name first.</p>`)
		return
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		fmt.Fprintf(w, `<p class="error">Please keep your name to %d letters or fewer.</p>`, maxNameLength)
		return
	}

	err = saveName(name)
	if err != nil {
		log.Printf("database error: %v", err)
		fmt.Fprint(w, `<p class="error">Sorry, I could not save your name.</p>`)
		return
	}

	fmt.Fprintf(w, "<p>Nice to meet you, <strong>%s</strong>! I saved your name.</p>", template.HTMLEscapeString(name))

	names, err := loadNames()
	if err != nil {
		log.Printf("database error: %v", err)
		return
	}
	err = indexTmpl.ExecuteTemplate(w, "names", names)
	if err != nil {
		log.Printf("template error: %v", err)
	}
}

func main() {
	openDB()
	defer db.Close()

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/testimonials", testimonialsHandler)
	http.HandleFunc("/videos", videosHandler)
	http.HandleFunc("/time", timeHandler)
	http.HandleFunc("POST /greet", greetHandler)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	server := &http.Server{
		Addr:              getenv("ADDR", "localhost:8080"),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Listening on http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
