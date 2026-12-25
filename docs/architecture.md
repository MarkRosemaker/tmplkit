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
text as it is and as it would be: those of the first change that renders
otherwise, past any that does not, such as a line indented anew. The caller
leaves that file as it is.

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
module's own templates, and in its pages where the module holds its content
folder too:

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
- `contract`: a contract that declares what Vet cannot read, a partial or
  shortcode reading a parameter its contract does not declare, a partial or
  render hook that returns where its contract declares no return, or the
  other way round, and a shortcode that reads what is between its tags
  where its contract declares no `inner`, or the other way round, or reads a
  parameter with a position only by position or only by name.
- `params`: a call that passes a partial a parameter its contract does
  not declare, leaves out one it needs, or passes a string, number or
  bool to a partial that takes its parameters by name; and a shortcode call
  in a page that does the same, gives a parameter a value of the wrong type,
  or is closed where its contract declares no `inner`, or the other way
  round.
- `shortcode`: a shortcode tag in a page that Hugo cannot read. The rest of
  the page is not checked.

The members of `page` depend on the page, so they are not checked, nor are
the fields and methods of variables and of what a call returns. Of dot, only
a partial's parameters are checked, against its contract.

### Contracts

A partial's contract is the comment it starts with, where the comment's
first word names the partial as a call does, up to the first dot of its
file name and ignoring case, as `img/alt` for `partials/img/alt.html`.
Another comment is prose, and a partial without a contract is not checked
against one. The first paragraph says what the partial does. The last,
where there is more than one, declares, a line each:

- `name type` or `name type optional`: a parameter the partial takes by
  name, in a `dict`;
- `. type` or `. type optional`: the one value the partial takes instead;
- `returns type`: what it returns. Without it, the partial has no `return`.

A type is a Go type: one Go predeclares, one from a package, as
`page.Page`, or a slice, map or pointer of those. Vet checks that it is
one, not what it names.

A render hook Hugo calls, a file in a `_markup` folder named `render-`
and a kind Hugo knows, as `render-link.html` or
`render-codeblock-mermaid.html`, has a contract too, its first word the
file's name up to the first dot. Hugo gives the hook its dot and takes
nothing back, so the contract declares that dot and nothing else, as
`. hooks.LinkContext`, the type `hugo.gen.go` holds for the kind of hook.

A contract Vet cannot read is reported, and checks neither the partial nor
the calls to it. Where two modules define a partial, the calls are checked
against the first one's contract, the module's own before those it
imports.

In the partial, Vet reads dot as what the partial is given until a `with`
or `range` moves it, and `$` as that throughout: a field of either, and
`index` or `isset` with a key written out, must name a parameter. A partial
that takes one value as `.` may read anything of it, and be given any
`dict`.

Of a call, Vet checks what it can see. Where it passes a `dict` with a
value for each key, each key written out must be a parameter, and where
all are, so must each parameter that is not optional be a key. Where it
passes nothing or `nil`, the partial must need no parameter and no `.`.
Where it passes a string, number or bool, the partial must not take
parameters by name. Any other value, such as `.` or a variable, could be
anything, so it is not checked.

### Shortcode contracts

A shortcode, a file in `shortcodes/` or `_shortcodes/`, has a contract as a
partial does, its first word the shortcode's name, as `spotify/track` for
`shortcodes/spotify/track.html`. A call gives a shortcode its parameters all
by position or all by name, so its contract declares, a line each:

- `name type` or `name type optional`: a parameter a call gives by name;
- `N name type` or `N name type optional`: one a call gives by name or at
  position `N`, counting from 0. The positions run from 0 without a gap,
  and none that is needed comes after one that is optional;
- `inner type` or `inner type optional`: what a call takes between its
  tags. Where it is needed, a call is closed; where it is optional, a call
  may close itself instead, as `{{< name />}}`.

A shortcode returns nothing and Hugo gives it its own dot, so its contract
declares neither `returns` nor `.`. A call writes each value as text, and
Hugo makes one quoted a string and one not quoted a bool, an int or a
float64 where it reads as one, else a string, so a parameter's type is
`string`, `bool`, `int`, `float64` or `any`. An int fits a float64.

In the shortcode, while dot is the shortcode, and through `$` throughout,
each `.Get` with a position or name written out, and each field of
`.Params` or `index` or `isset` on it with a key written out, must be a
parameter the contract declares. A parameter with a position is read both
ways, as `.Get 0` and `.Get "id"`, so that a call may give it either way:
Hugo leaves the other way empty. That is not reported where the shortcode
also reads a parameter Vet cannot name, such as `.Get $key` or `.Params`
whole. `.Inner` or `.InnerDeindent` is read where the contract declares
`inner`, and only there.

A page is a file of the content folder with an extension Hugo reads as
content, such as `.md` or `.html`. Vet reads its shortcode tags as Hugo's
page lexer does: past the front matter, skipping a tag escaped as
`{{</* name */>}}` and a call to a shortcode defined inline, and pairing
each closing tag with the latest open call of the same name. A page that
starts with `{` starts with JSON front matter, to Hugo and to Vet. Each call
to a shortcode whose contract Vet can read is checked against it, the
module's own before those it imports, by its name as Hugo looks it up,
ignoring case.

## Lint

`Lint` takes a module's templates alone and walks them as `Vet` does. It
reports, as Go's linters report an exported name without a doc comment:

- `doc`: a partial, shortcode or render hook that does not start with its
  contract. It may start with whitespace, then must start with a comment
  whose first word names it.

Whether the contract declares what Vet can read is Vet's to report, so the
two together hold every partial, shortcode and render hook to a contract
that holds.

## Doc

`Doc` takes a module's templates alone and walks them as `Lint` does. For
each partial, shortcode and render hook it reads the contract as `Vet` does:
what it says before it declares, and the dot, parameters, positions, inner
content and return it declares, leaving out a line `Vet` reports. A template
without a contract is listed with none. Partials come first, then
shortcodes, then render hooks, each by name.

`Reference.Markdown` writes that as Markdown for a file in a folder of the
module, such as `docs`: under a heading for each of the three, an index
linking each template's heading, with the first sentence of
what its contract says after its name, which that sentence starts with, then
each template: the rest of what it says, what it takes and returns, and a
link to its file in the module's `layouts` folder, relative to that folder.
The anchors are those GitHub gives the headings, a heading's text lowered,
with spaces made hyphens and all but letters, digits, hyphens and
underscores dropped, and `-1`, `-2` … added where a heading repeats an
earlier one's. Text from a contract is escaped so that Markdown renders it
as written: `\`, `` ` ``, `*`, `[`, `]`, `<`, `>` and `&` everywhere, `_` but
between two letters or digits, where it marks nothing, and a line's start
that Markdown would take for a heading, a list item, a rule or a fence. A
word holding `://` is left as it is, so that GitHub links it.

## Hugo's tables

`hugo.gen.go` holds Hugo's template functions with the number of arguments
each takes, the members of each namespace, the partials Hugo embeds, and
what Hugo gives each kind of render hook as dot.
`internal/hugo` writes it. It is a module of its own, so tmplkit does not
require Hugo. It reads the functions as `hugo gen docshelper` does: it runs
Hugo's registry and reflects on what each namespace registers and returns,
leaving out a leading `context.Context`, which Hugo passes itself. The
partials come from Hugo's source in the module cache. The render hooks'
dots are Hugo's types, by the names Hugo gives the kinds of hook. `make hugo` runs it,
and a test fails while `internal/hugo/go.mod` requires a Hugo other than
the one the file was written from.

## gotmplfmt

gotmplfmt's formatter is an internal package, so `Format` runs the binary,
which formats standard input to standard output. Tests run their fake
formatters in process; the tests of running gotmplfmt find the test binary
on PATH under that name, acting as a fake.
