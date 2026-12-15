// Step 2: serve a real HTML page using a template.
//
// Run it with:   go run .
// Then open:     http://localhost:8080

// Every Go file starts by saying which "package" it belongs to.
// The special name "main" means: this package builds into a program you can
// run (not a library). Go looks for a function called main() in it to start.
package main

// "import" pulls in other packages we want to use. All of these come with Go
// itself (the "standard library"), so there is nothing to download.
import (
	"html/template" // NEW: fills in HTML files with data, safely
	"log"           // printing messages with a timestamp, and stopping on errors
	"net/http"      // everything needed to run a web server
	"time"          // NEW: dates and times (we show the current time)
)

// page is the data we hand to the template. A "struct" is a group of named
// fields, like a small record. Each field name starts with a capital letter,
// which in Go means "exported" (visible from outside this package). The
// template package can only read exported fields, so this matters!
type page struct {
	Title string // shown in the browser tab and as the heading
	Path  string // the path the browser asked for, e.g. "/"
	Now   string // the current time, already formatted as text
}

// tmpl holds our parsed template. We read and parse the file ONCE, when the
// program starts, instead of on every request.
//
// template.ParseFiles reads templates/index.html and checks its syntax.
// It returns two things: the template and an error. template.Must is a
// small helper that says "if there was an error, stop the program right
// now". That's what we want at startup: a broken template should fail
// loudly, not when the first visitor arrives.
var tmpl = template.Must(template.ParseFiles("templates/index.html"))

// indexHandler answers every request (see main below) with our HTML page.
// It has the same shape as helloHandler in step 1:
//   - w (http.ResponseWriter) is where we write our answer back to the browser.
//   - r (*http.Request) describes what the browser asked for.
func indexHandler(w http.ResponseWriter, r *http.Request) {
	// Build the data for this request: a page value with its fields
	// filled in by name.
	data := page{
		Title: "Hello from Go templates",
		Path:  r.URL.Path,
		// time.Now() is the current time. Format turns it into text.
		// Go's format strings use a fixed example date (Mon Jan 2 15:04:05
		// 2006) to describe the layout you want. Odd, but easy once you know.
		Now: time.Now().Format("Mon Jan 2 15:04:05 2006"),
	}

	// Execute runs the template: it writes the HTML to w, swapping every
	// {{.Title}}, {{.Path}} and {{.Now}} for the matching field of data.
	//
	// html/template also "escapes" the data: if Path contained something
	// like <script>, it would be shown as text instead of run as code.
	// That protection is why we use html/template and not text/template.
	err := tmpl.Execute(w, data)
	if err != nil {
		// Go has no exceptions; functions return an error instead, and we
		// check it with "if err != nil". Here we just log it on the server.
		log.Printf("template error: %v", err)
	}
}

// main is where the program starts running.
func main() {
	// "/" matches every path that nothing more specific matches, so every
	// page you visit goes to indexHandler.
	http.HandleFunc("/", indexHandler)

	// "localhost:8080" means port 8080, but only for connections from this
	// same computer. Because nothing outside can connect, Windows doesn't
	// pop up its firewall question every time we run the program. (In
	// step 1 we used ":8080", which means "every network address". We'll go
	// back to that when we deploy, so other computers can reach the site.)
	addr := "localhost:8080"

	log.Printf("Listening on http://%s", addr)

	// ListenAndServe starts the server and waits for requests forever.
	// It only returns if something goes wrong (e.g. the port is in use).
	log.Fatal(http.ListenAndServe(addr, nil))
}
