Formats Go templates, as gofmt formats Go code, without changing what they
render. It runs [gotmplfmt](https://github.com/gohugoio/gotmplfmt), the Hugo
maintainer's formatter, and checks its work: where gotmplfmt puts a newline
beside an action, that newline is rendered, so tmplkit trims it with `{{-` or
`-}}`, and where no trim marker can undo a change, it refuses to format the
file. In HTML and XML it goes further than gotmplfmt, as gofumpt goes further
than gofmt: no whitespace at the end of a line, no run of blank lines, and no
blank line right inside a block.

It also vets them, as go vet does Go code: it reports a partial that no
module defines, a function or namespace member Hugo does not have, a call
with the wrong number of arguments, and a `templates.Exists` that is always
false. Hugo finds these only when it renders the template, or never. A
partial can declare what it takes and returns in the comment it starts with,
and Vet holds the partial and every call to it to that contract. So can a
shortcode, and Vet holds it to its contract too, with every call to it in
the module's pages.

It lints them, as Go's linters do Go code: every partial, shortcode and
render hook starts with its contract, as every exported Go name has a doc
comment.
From those contracts it writes a reference, as go doc does from doc
comments: each partial, shortcode and render hook with what it does, what it
takes and what it returns.
