# Architecture

## Format

`Format` parses the template with `text/template/parse`, without asking which
functions exist, so it reads Hugo's templates as well as any others. It runs
gotmplfmt on the template, parses the result and compares the two parse
trees.

Actions, the pipelines of `if`, `range` and `with`, and the templates a file
defines must match exactly. Text must render the same:

- In a text format, such as `robots.txt`, byte for byte.
- In HTML and XML, told by the extensions `.html`, `.htm`, `.xml`, `.svg`,
  `.rss` and `.atom`, the same words, where one run of whitespace may stand
  for another but whitespace may not appear or disappear at either end of a
  text node. The content of `pre`, `textarea`, `script` and `style` must
  match byte for byte.

Where gotmplfmt adds whitespace at the start or end of a text node, or puts a
text node of whitespace alone between two actions, a trim marker undoes it:
`-}}` on the action before or `{{-` on the action after. `Format` adds those
markers to gotmplfmt's output, runs gotmplfmt again and compares again, until
nothing is left to trim, for at most eight rounds. It trims only where
gotmplfmt added whitespace: a marker between every two adjacent actions,
added beforehand, would also land where gotmplfmt keeps the two on one line.

Any other difference is an `*OutputError` with the file, the line and the
text as it is and as it would be. The caller leaves that file as it is.

A comment renders nothing, and the parse tree leaves it out, so the text on
either side of one is two text nodes, compared one by one. A trim marker on
the comment trims what gotmplfmt put around it.

## Tidying

Each round, before the comparison, `Format` tidies gotmplfmt's output in HTML
and XML. In each text node, outside the content of `pre`, `textarea`,
`script` and `style`, it removes the whitespace at the end of a line, makes a
run of blank lines one, and removes a blank line that starts or ends the
body of a block: an `if`, `range` or `with`, either branch, or a template a
`define` or `block` names. Each of these shortens a run of whitespace without
emptying it, which the comparison accepts, so it checks the tidied template
as it checks gotmplfmt's. In a text format the whitespace renders, and the
template is left as gotmplfmt wrote it.

## Vet

`Vet` takes a module's templates and those of the modules it imports, each
a `Module` holding its layouts folder, and parses them as `Format` does. Files
and folders whose names start with a dot are skipped. It reports, in the
module's own templates:

- `partial`: `partial`, `partialCached`, `partials.Include` or
  `partials.IncludeCached` called by a name written out, which no template
  in `partials/` or `_partials/` of any of the modules matches, nor a
  `define` of a name in those folders, nor a partial Hugo embeds. Names
  match as Hugo looks them up, ignoring case, by folder, by name up to the
  first dot and by extension, `.html` where the call gives none: `card`
  matches `card.en.html`. A name starting `./` or `../` is relative to the
  calling partial. A call inside an `if` or `with` that asks
  `templates.Exists` for the partial, or for a name Vet cannot read, is left
  alone.
- `exists`: `templates.Exists` asking for a name written out that has no
  extension. It takes a template's path, such as `_partials/head/csp.html`,
  and is always false for `head/csp`.
- `func`: a function neither Hugo nor `text/template` has, and a member a
  Hugo namespace does not have, as `strings.Contians`.
- `args`: a function or namespace member given the wrong number of
  arguments. A value piped in is the last argument. A function named as an
  argument, as `now` in `printf "%v" now`, is called with none. `return f x`
  calls `f x`, as Hugo evaluates it.

The members of `page` depend on the page, so they are not checked, nor are
the fields and methods of dot, of variables and of what a call returns.

## Hugo's tables

`hugo.gen.go` holds Hugo's template functions with the number of arguments
each takes, the members of each namespace, and the partials Hugo embeds.
`internal/hugo` writes it. It is a module of its own, so tmplkit does not
require Hugo. It reads the functions as `hugo gen docshelper` does: it runs
Hugo's registry and reflects on what each namespace registers and returns,
leaving out a leading `context.Context`, which Hugo passes itself. The
partials come from Hugo's source in the module cache. `make hugo` runs it,
and a test fails while `internal/hugo/go.mod` requires a Hugo other than
the one the file was written from.

## gotmplfmt

gotmplfmt's formatter is an internal package, so `Format` runs the binary,
which formats standard input to standard output. Tests run their fake
formatters in process; the tests of running gotmplfmt find the test binary
on PATH under that name, acting as a fake.
