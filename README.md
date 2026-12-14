# learn-go

Learning Go by building a small website, one step at a time: a Go backend with
an [htmx](https://htmx.org) frontend. Each step is a small change you can read
in one sitting.

| Step | What it adds |
| ---- | ------------ |
| **1** | **Hello-world web server (plain text)** ← you are here |
| 2 | HTML pages with `html/template` |
| 3 | Static files, and loading htmx |
| 4 | First htmx swap |
| 5 | Forms with htmx |
| 6 | Saving data in SQLite |
| 7 | Polish and deploy |

## Running it

You need Go 1.22 or newer (`go version` to check).

```sh
go run .
```

Then open <http://localhost:8080> in your browser. Press `Ctrl+C` in the
terminal to stop the server.

## Step 1: a hello-world web server

**What's new:** two files.

- `go.mod` says "this folder is a Go module" and gives it a name
  (`github.com/davidm203/learn-go`). It also records the minimum Go version.
  Later, when we use outside libraries, they get listed here too.
- `main.go` is the whole program: about 15 lines of code plus comments.

Every page you visit (try `/`, `/anything`, `/foo/bar`) gets a plain-text reply
that tells you which path you asked for.

### Key Go ideas in this step

- **`package main`**: every Go file belongs to a package. A package named
  `main` builds into a runnable program, and Go starts it by calling the
  `main()` function.
- **`import`**: brings in other packages. We only use the standard library,
  which ships with Go: `fmt` (formatting text), `log` (logging), and
  `net/http` (the web server).
- **Handlers**: a handler is a function with this exact shape:

  ```go
  func helloHandler(w http.ResponseWriter, r *http.Request)
  ```

  `r` is the incoming request (what the browser asked for), and `w` is where
  you write the response. Go calls your handler once for every request.
- **`http.HandleFunc("/", helloHandler)`**: connects a URL path to a handler.
  The pattern `"/"` matches every path that nothing more specific matches,
  which is why `/anything` also works.
- **`http.ListenAndServe(":8080", nil)`**: starts the server on port 8080 and
  blocks (waits) forever, answering requests. `nil` means "use the handlers
  registered with `http.HandleFunc`".
- **Errors are values**: Go has no exceptions. Functions that can fail return
  an `error`. `ListenAndServe` only returns if it fails (for example, the port
  is already in use), and `log.Fatal` prints that error and exits.
- **`:=`**: declares a new variable and lets Go work out its type, as in
  `addr := ":8080"`.

### Try this

1. Change the text in `fmt.Fprintf`, stop the server with `Ctrl+C`, and run
   `go run .` again. (Go compiles your program each time; there is no
   auto-reload.)
2. Add a second handler, say `aboutHandler`, and register it with
   `http.HandleFunc("/about", aboutHandler)`. Notice that `/about` now goes to
   the new handler and everything else still goes to `helloHandler`.
