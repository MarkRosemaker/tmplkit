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
