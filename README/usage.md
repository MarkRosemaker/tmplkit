```sh
go get github.com/MarkRosemaker/tmplkit
```

Format runs the gotmplfmt on PATH:
`go install github.com/gohugoio/gotmplfmt@latest`.

```go
out, err := tmplkit.Format(ctx, "layouts/partials/a.html", src)

var oe *tmplkit.OutputError
if errors.As(err, &oe) { // gotmplfmt would change what the template renders
	log.Printf("%s:%d left as it is", oe.Name, oe.Line)
}

tmplkit.Formats("layouts/index.json") // false: Format returns it as it is
```

Vet takes a module's layouts folder and those of the modules it imports:

```go
problems, err := tmplkit.Vet(
	tmplkit.Module{Path: "github.com/faetools/module-util", Layouts: os.DirFS("layouts")},
	tmplkit.Module{Path: "github.com/faetools/module-helpers", Layouts: os.DirFS("../module-helpers/layouts")},
)

for _, p := range problems {
	fmt.Println(p) // partials/inner-map.html:1: partial "nested-inner" is defined neither here, in a module imported, nor by Hugo
}
```

A partial's contract is the comment it starts with, its first word the
partial's name. Its last paragraph declares a parameter on each line, or the
one value the partial takes as `.`, and what it returns:

```
{{/*
card shows a summary of a page.

page    page.Page
size    int  optional
returns template.HTML
*/}}
```

Vet then reports `{{ partial "card" (dict "sise" 3) }}`, which passes a parameter
card does not declare and leaves out `page`, and a `.titel` in card, which reads
one.

A render hook's contract declares the dot Hugo gives it, as
`. hooks.LinkContext` for `_markup/render-link.html`, and nothing else.

A shortcode's contract declares the parameters a call gives it by name, or
by position too where the line starts with the position, and what the call
takes between its tags as `inner`. The shortcode reads a parameter with a
position both ways, as `.Get 0` and `.Get "id"`:

```
{{/*
spotify/track embeds a Spotify track.

0 id    string
1 theme int    optional
height  int    optional
*/}}
```

A shortcode that writes whatever attributes a call gives it, as one that
ranges over `.Params` does, declares `... string`: any other parameter by
name, of that type.

Vet checks the shortcode calls in a module's pages against those contracts
where the module holds its content folder too:

```go
problems, err := tmplkit.Vet(
	tmplkit.Module{Path: "example.com/site", Layouts: os.DirFS("layouts"), Content: os.DirFS("content")},
	tmplkit.Module{Path: "github.com/faetools/module-spotify", Layouts: os.DirFS("../module-spotify/layouts")},
)
```

It reports `{{< spotify/track 7cdy4 dark >}}`, which gives `theme` a string, and
a `{{< spotify/track >}}` that leaves out `id`.

Lint reports each partial, shortcode and render hook that does not start
with its contract:

```go
problems, err := tmplkit.Lint(tmplkit.Module{Path: "github.com/faetools/module-images", Layouts: os.DirFS("layouts")})
```

Doc reads the contracts into a reference, which Markdown writes for a file
in a folder of the module, linking each template to its file:

```go
ref, err := tmplkit.Doc(tmplkit.Module{Path: "github.com/faetools/module-images", Layouts: os.DirFS("layouts")})

os.WriteFile("docs/reference.md", ref.Markdown("docs"), 0o644)
```
