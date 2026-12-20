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
