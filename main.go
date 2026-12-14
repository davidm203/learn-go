// Step 1: the smallest possible Go web server.
//
// Run it with:   go run .
// Then open:     http://localhost:8080

// Every Go file starts by saying which "package" it belongs to.
// The special name "main" means: this package builds into a program you can
// run (not a library). Go looks for a function called main() in it to start.
package main

// "import" pulls in other packages we want to use. Both of these come with Go
// itself (the "standard library"), so there is nothing to download.
import (
	"fmt"      // formatting and printing text (like printf in other languages)
	"log"      // printing messages with a timestamp, and stopping on errors
	"net/http" // everything needed to run a web server
)

// helloHandler is a "handler": a function that answers one web request.
//
// Go calls it for us every time a browser asks for a page. It always gets
// the same two arguments:
//   - w (http.ResponseWriter) is where we write our answer back to the browser.
//   - r (*http.Request) describes what the browser asked for (URL, method, ...).
//     The * means it's a pointer: we get a reference to the request, not a copy.
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// Fprintf = "format and print to" something. Here that something is w,
	// so the text goes back to the browser as the body of the response.
	// %s is replaced by r.URL.Path, the path that was requested (e.g. "/").
	fmt.Fprintf(w, "Hello from Go! You asked for: %s\n", r.URL.Path)
}

// main is where the program starts running.
func main() {
	// Register our handler: "when a request comes in for / (or anything below
	// it, since nothing more specific is registered), call helloHandler".
	http.HandleFunc("/", helloHandler)

	// := declares a new variable and sets it in one go. Go figures out the
	// type (a string) by itself.
	addr := ":8080" // ":8080" means port 8080 on every network address of this computer

	log.Printf("Listening on http://localhost%s", addr)

	// ListenAndServe starts the server and then waits for requests forever.
	// It only returns if something goes wrong (for example, the port is
	// already in use). Go functions report problems by returning an error,
	// and log.Fatal prints that error and exits the program.
	log.Fatal(http.ListenAndServe(addr, nil))
}
