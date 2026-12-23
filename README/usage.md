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

A render hook's contract declares the dot Hugo gives it, as
`. hooks.LinkContext` for `_markup/render-link.html`, and nothing else.

Lint reports each partial and render hook that does not start with its
contract:

```go
problems, err := tmplkit.Lint(tmplkit.Module{Path: "github.com/faetools/module-images", Layouts: os.DirFS("layouts")})
```

Vet then reports `{{ partial "card" (dict "sise" 3) }}`, which passes a parameter
card does not declare and leaves out `page`, and a `.titel` in card, which reads
one.

Doc reads the contracts into a reference, which Markdown writes for a file
in a folder of the module, linking each template to its file:

```go
ref, err := tmplkit.Doc(tmplkit.Module{Path: "github.com/faetools/module-images", Layouts: os.DirFS("layouts")})

os.WriteFile("docs/reference.md", ref.Markdown("docs"), 0o644)
```
