# learn-go

Learning Go by building a small website, one step at a time: a Go backend with
an [htmx](https://htmx.org) frontend. Each step is a small change you can read
in one sitting.

| Step | What it adds |
| ---- | ------------ |
| 1 | Hello-world web server (plain text) |
| 2 | HTML pages with `html/template` |
| 3 | Static files, and loading htmx |
| 4 | First htmx swap |
| 5 | Forms with htmx |
| 6 | Saving data in SQLite |
| 6+ | One scrolling page with a menu |
| 6++ | More pages, a shared layout and a "More" menu |
| 6+++ | Styling with Pico.css |
| **7** | **Putting the site online with Fly.io** ← you are here |

## Running it

You need Go installed (`go version` to check). If your Go is older than the
version in `go.mod`, `go run .` downloads the newer one for you the first
time.

```sh
go run .
```

Then open <http://localhost:8080> in your browser. Press `Ctrl+C` in the
terminal to stop the server.

Run it from the top folder of the project (the one with `main.go` in it),
because the program looks for the `templates/` folder relative to where you
start it.

The server only accepts connections from your own computer
(`localhost:8080`), so Windows won't ask about the firewall each time you
run it.

## Step 7: putting the site online with Fly.io

**What's new:** the site can now run on [Fly.io](https://fly.io), so anyone
can visit it at `https://<your-app>.fly.dev`. On your computer it still runs
exactly as before with `go run .`.

- `main.go` (changed) reads two settings from *environment variables*, with
  the old values as defaults: `ADDR` (where to listen, `localhost:8080`) and
  `DB_PATH` (the database file, now `ssdata.db`). On Fly they are set in
  `fly.toml`.
- `main.go` also uses an `http.Server` with timeouts, so a slow or stuck
  visitor can't hold the server forever, and `greetHandler` refuses forms
  over 1 KB (`http.MaxBytesReader`) and names over 50 letters. The name box
  in `templates/index.html` has `maxlength="50"` too.
- `Dockerfile` (new) is the recipe Fly uses to build your site into a small
  Linux "image": compile the program, then copy it with `templates/` and
  `static/`.
- `fly.toml` (new) is Fly's settings file: the app name, the region, the two
  environment variables, and a *volume* (a disk that survives restarts and
  deploys) at `/data`, where `ssdata.db` lives.
- The database file was renamed from `learn-go.db` to `ssdata.db`. To keep
  your saved names, rename your old file to `ssdata.db`. Otherwise a new
  empty one is created.

### Putting it online (first time)

Fly asks for a credit card. A site this small, with one machine that stops
when nobody visits, costs very little; check <https://fly.io/pricing>.

1. Sign up at <https://fly.io/app/sign-up>.
2. Install the `fly` tool. Open PowerShell and run:
   `pwsh -Command "iwr https://fly.io/install.ps1 -useb | iex"`
   (if it says `pwsh` is not found, use `powershell` instead of `pwsh`).
   Close PowerShell and open it again.
3. `cd` into the project folder, then log in: `fly auth login`
4. Create the app: `fly apps create learn-go-davidm203`
   (if the name is taken, pick another and change `app =` in `fly.toml`).
5. Create the disk: `fly volumes create data --size 1 --region iad`
   and answer `y` to the warning.
6. Deploy: `fly deploy --ha=false`
7. Open it: `fly open`

`iad` is Virginia, USA. To be closer to your visitors, pick another region
from `fly platform regions` and use it in both `fly.toml`
(`primary_region`) and step 5.

### Updating the site later

After a change is merged: `git checkout main`, `git pull`, then `fly deploy`.

### Try this

1. Run `fly logs` and visit your site. You'll see the same
   `Listening on ...` line you see locally.
2. Run `fly status`. After a few idle minutes the machine shows as
   `stopped`; visit the site and it starts again in a second or two.
3. Run the site locally on another port: in PowerShell,
   `$env:ADDR="localhost:9000"; go run .` and open
   <http://localhost:9000>. (Run `Remove-Item Env:ADDR` to go back.)
4. Paste a 60-letter name into the form with your browser's developer tools
   (remove `maxlength` from the input first) and see the server refuse it.
5. Look inside the volume: `fly ssh console`, then `ls -l /data`, then
   `exit`.

## Extra: styling with Pico.css

**What's new:** the site uses [Pico.css](https://picocss.com), a small CSS
file that styles plain HTML. Headings, the menu, buttons and the form look
polished, and the site turns dark when your computer is in dark mode.

- `static/pico.min.css` (new) is Pico 2.1.1, downloaded once and kept in the
  repo, like htmx.
- `templates/layout.html` (changed) loads Pico before our own `style.css`,
  so our rules win. The menu follows Pico's pattern: a `<nav>` with two
  `<ul>` lists (site name on the left, links on the right), and the page
  sits in `<main class="container">` to keep it centered.
- `templates/testimonials.html` (changed): each testimonial is an
  `<article>`, which Pico draws as a card.
- `templates/index.html` (changed): the name box and Send button sit in a
  `<fieldset role="group">`, so they join into one bar. The time button gets
  `aria-busy="true"` while its request runs, which makes Pico show a spinner.
- `static/style.css` (changed) shrank to what Pico doesn't do: smooth
  scrolling, the sticky menu and the dashed boxes. Its colors now come from
  Pico's variables, like `var(--pico-primary)`, so they also work in dark
  mode.

### Try this

1. Switch your computer between light and dark mode and reload. Or force one
   with `<html lang="en" data-theme="dark">` in `layout.html`.
2. Pico comes in other colors. Add this to `static/style.css`:
   `:root { --pico-primary: #00758f; }` and reload. Links and the menu
   change color. (Buttons use `--pico-primary-background`.)
3. See the spinner: add `time.Sleep(2 * time.Second)` at the top of
   `timeHandler`, restart, and click the time button.
4. Give the Send button the same spinner by copying the two `hx-on`
   attributes from the time button onto the `<form>`, changing `this` to
   `this.querySelector('button')`.
5. Remove the Pico `<link>` line from `layout.html` and reload to see how
   much it was doing.

## Extra: more pages, a shared layout and a "More" menu

**What's new:** two new pages, <http://localhost:8080/testimonials> and
<http://localhost:8080/videos>, reached from a "More" menu at the right of
the top bar. Every page shares the same header and menu, written once.

- `templates/layout.html` (new) holds the parts every page has: `<head>`
  and the `<nav>`. Where the page's own part goes, it says
  `{{template "content" .}}`.
- `templates/index.html`, `testimonials.html`, `videos.html` each fill in
  that hole with `{{define "content"}} ... {{end}}`.
- `main.go` (changed): `parsePage` loads the layout plus one page file, so
  each page has its own template. `render` runs the `"layout"` template.
  `testimonialsHandler` and `videosHandler` are the new routes. The
  testimonials are a plain Go slice for now; later they can come from the
  database.
- The menu links are now `/#about` instead of `#about`, so they also work
  from the other pages: they go back to the home page, at that section.
- The "More" dropdown is plain HTML: `<details>` opens and closes when you
  click its `<summary>`, no JavaScript needed. `static/style.css` places the
  list under it.

### Try this

1. Add a fourth testimonial to the `testimonials` slice in `main.go` and
   restart. It shows up on the page without touching the template.
2. Change the menu text in `templates/layout.html` and reload any page.
   All pages change, because they share that one file.
3. Add an "FAQ" page: a `templates/faq.html` with `{{define "content"}}`,
   a `faqTmpl = parsePage("faq.html")`, a handler, a route, and a link in
   the "More" list.
4. Add the `open` attribute, `<details class="dropdown" open>`, and reload.
   The dropdown now starts open.

## Extra: one scrolling page with a menu

**What's new:** the page is split into sections, with a menu at the top that
stays in view while you scroll. Clicking a menu link glides down to that
section. This is all HTML and CSS; `main.go` didn't change.

- `templates/index.html` (changed) wraps each part of the page in a
  `<section>` with an `id`, and the new `<nav>` links to them with `#`, like
  `href="#guests"`. The time section is `id="clock"` because `id="time"` is
  already the box htmx swaps into, and an `id` must be unique on the page.
- `static/style.css` (changed): `scroll-behavior: smooth` makes the jump
  glide, `position: sticky` keeps the menu at the top, and
  `scroll-margin-top` stops the menu from covering a section's heading.

### Try this

1. Click a menu link and look at the address bar: it ends in `#guests`.
   Copy that address into a new tab and it opens at that section.
2. Use the browser's Back button after clicking a few links. It goes back
   through the sections you visited.
3. Remove `scroll-behavior: smooth` and reload. Links now jump instantly.
4. Remove `scroll-margin-top` and click "Guests". The menu now covers the
   heading.
5. Add your own section: a `<section id="contact">` with some text, and a
   `<a href="#contact">Contact</a>` in the `<nav>`.

## Step 6: saving data in SQLite

**What's new:** the names people send are saved in a small database file,
`ssdata.db`, so they are still there after you restart the server. The
page lists everyone who said hello, newest first.

- `main.go` (changed) opens the database when the program starts, creates a
  `names` table if it isn't there yet, saves each name in `greetHandler`, and
  reads them all back in `indexHandler`.
- `templates/index.html` (changed) shows the list with `{{range .Names}}`.
  The `{{else}}` part is used when the list is empty. The list is wrapped in
  `{{block "names" .Names}}`, which gives that piece of the page a name.
- The list updates without a reload: after saving, `greetHandler` also sends
  the `"names"` block with `tmpl.ExecuteTemplate`. Its `hx-swap-oob="true"`
  ("out of band") tells htmx to swap it in over the list with the same `id`,
  even though the form's target is the greeting box.
- `.gitignore` (new) tells git to ignore `*.db` files, so your saved names
  stay on your computer and don't end up on GitHub.

**Our first outside library.** Go's standard library knows how to *talk* to
databases (`database/sql`) but doesn't include SQLite itself, so we use
[`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite). It's written
in pure Go, so it works on Windows without installing a C compiler.

- `go.mod` now lists it under `require`, plus the libraries *it* uses.
- `go.sum` (new) holds a checksum for each of those libraries. Go checks
  every download against it, so you get exactly the same code every time.
  You never edit it by hand; commit it along with `go.mod`.
- The first `go run .` downloads everything automatically (it takes a
  moment). After that it's cached and starts as fast as before.

### Try this

1. Send a few names, stop the server (`Ctrl+C`), run `go run .` again and
   reload. The names are still there. Delete `ssdata.db` and restart to
   start over with an empty list.
2. Change `ORDER BY id DESC` to `ORDER BY name` in `loadNames` to sort the
   list alphabetically.
3. Add `LIMIT 5` to the end of that query to show only the latest five.
4. Show when each name was saved. Select `created_at` too, scan it into a
   second variable, and change `Names` to a slice of a small struct with
   `Name` and `When` fields.

## Step 5: forms with htmx

**What's new:** a form where you type your name. htmx sends it to the server
and puts the server's reply under the form, without reloading the page.

- `templates/index.html` (changed) has a `<form>` with `hx-post="/greet"` and
  `hx-target="#greeting"`.
- `main.go` (changed) has `greetHandler`, which reads the name with
  `r.FormValue("name")`. It is registered as `"POST /greet"`, so it only
  answers POST requests.
- `static/style.css` (changed) styles the input box and the error message.

### Try this

1. Press Send with the box empty, or with only spaces. You get the error
   message instead of a greeting.
2. Type `<b>Bob</b>` as your name. It shows up as text, not bold, because
   `template.HTMLEscapeString` makes it safe. Remove that call in
   `greetHandler`, restart, and try again to see the difference.
3. Press `F12`, open the Network tab and send the form. Click the `greet`
   request and look at the Payload tab: that's the form data htmx sent.
4. Add a second input with `name="city"` to the form, read it in
   `greetHandler` with `r.FormValue("city")`, and put it in the reply.
5. Add `hx-on::after-request="this.reset()"` to the `<form>` so the box is
   emptied after each send.

## Step 4: the first htmx swap

**What's new:** a button that asks the server for a small piece of HTML and
puts it into the page, without reloading the whole page.

- `templates/index.html` (changed) has a button with two htmx attributes:
  `hx-get="/time"` (which URL to ask) and `hx-target="#time"` (where to put
  the answer).
- `main.go` (changed) has a new handler, `timeHandler`, on `/time`. It sends
  back just one `<p>` with the current time, not a full page.
- `static/style.css` (changed) styles the button and the box.

No JavaScript was written: htmx reads the attributes and does the request
and the swap for you.

### Try this

1. Open <http://localhost:8080/time> directly. That small piece of HTML is
   all the server sends when you click the button.
2. Press `F12`, open the Network tab and click the button. You'll see a
   request to `/time` each time, while the page itself stays put.
3. Add `hx-swap="beforeend"` to the button and click a few times. Now each
   answer is added below the last one instead of replacing it.
4. Change the format in `timeHandler` to `"15:04:05.000"` to show
   milliseconds. Remember to stop the server (`Ctrl+C`) and run `go run .`
   again, because Go code changes need a restart.

## Step 3: static files and htmx

**What's new:** the server now also hands out files from the `static/` folder
exactly as they are, so the page can load CSS and JavaScript.

- `static/style.css` (new) makes the page look a bit nicer.
- `static/htmx.min.js` (new) is htmx 2.0.11, downloaded once and kept in the
  repo, so the site works without reaching any other website.
- `main.go` (changed) has one new line: any URL starting with `/static/` is
  answered by `http.FileServer` from the `static/` folder.
- `templates/index.html` (changed) loads both files in its `<head>`.

htmx is loaded but doesn't do anything yet. That's step 4.

### Try this

1. Open <http://localhost:8080/static/style.css> and
   <http://localhost:8080/static/htmx.min.js> directly. The server sends the
   files as they are.
2. Change the `h1` color in `static/style.css` and reload the page. No
   restart needed: the file is read fresh on every request (unlike the
   template, which is read once when the program starts).
3. Open the browser's developer tools (`F12`), go to the Console tab and type
   `htmx.version`. If it prints `"2.0.11"`, htmx is loaded.
4. Visit `/static/` on its own and see what the file server shows you. Then
   try `/static/nothing-here.js` to see a 404.

## Step 2: an HTML page with `html/template`

**What's new:** the server now sends a real HTML page instead of plain text.

- `templates/index.html` (new) is an ordinary HTML file with a few
  placeholders in it, like `{{.Title}}`.
- `main.go` (changed) reads that file once at startup, and for every request
  fills in the placeholders with data: a title, the path you asked for, and
  the current time.

Reload the page and watch the time change. Try a path like
`/hello<b>there` and notice the `<b>` shows up as text: the template package
"escaped" it so it can't be treated as HTML.

### Key Go ideas in this step

- **Templates**: a template is text (here, HTML) with *actions* in
  `{{ }}`. `{{.Title}}` means "the `Title` field of the data I was given".
  The dot (`.`) is that data.
- **Structs**: `type page struct { ... }` defines a small record type with
  named fields. We fill one in per request and hand it to the template:

  ```go
  data := page{Title: "...", Path: r.URL.Path, Now: "..."}
  ```
- **Capital letters matter**: in Go, a name starting with a capital letter
  is *exported* (visible to other packages). The template package can only
  see exported fields, so they must be `Title`, not `title`.
- **Parse once, execute many times**: `template.ParseFiles` reads and checks
  the file. We do it once, in a package-level `var`, when the program starts.
  `tmpl.Execute(w, data)` then fills it in and writes the HTML to the browser.
- **`template.Must`**: wraps a call that returns `(template, error)` and
  stops the program if the error isn't `nil`. Good for startup: a typo in the
  template fails right away, not when someone visits.
- **Checking errors**: `if err != nil { ... }` is how Go code handles
  something going wrong. You'll write it a lot.
- **`html/template`, not `text/template`**: both work the same way, but the
  `html` one escapes data so that user input can't inject HTML or scripts.
  Always use it for web pages.
- **Template comments**: write comments in templates as `{{/* ... */}}`.
  (An HTML `<!-- -->` comment would *not* stop `{{ }}` actions inside it
  from running.)
- **Formatting times**: Go describes a date layout with an example date,
  always `Mon Jan 2 15:04:05 2006`. So `time.Now().Format("15:04")` gives
  just hours and minutes.

### Try this

1. Change `Title` in `main.go`, stop the server (`Ctrl+C`) and run
   `go run .` again.
2. Add a new field to the `page` struct (for example `Name string`), set it
   in `indexHandler`, and show it in `templates/index.html` with `{{.Name}}`.
3. Misspell a placeholder in the template, like `{{.Titel}}`, and reload.
   Look at the terminal: the error tells you exactly what went wrong.
4. Change the time format to show only the date, like `2006-01-02`.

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
