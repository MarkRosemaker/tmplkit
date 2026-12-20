Formats Go templates, as gofmt formats Go code, without changing what they
render. It runs [gotmplfmt](https://github.com/gohugoio/gotmplfmt), the Hugo
maintainer's formatter, and checks its work: where gotmplfmt puts a newline
beside an action, that newline is rendered, so tmplkit trims it with `{{-` or
`-}}`, and where no trim marker can undo a change, it refuses to format the
file. In HTML and XML it goes further than gotmplfmt, as gofumpt goes further
than gofmt: no whitespace at the end of a line, no run of blank lines, and no
blank line right inside a block.
