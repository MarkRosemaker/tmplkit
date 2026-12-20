# Roadmap

Work not yet done in this module.

## Stricter formatting

`Format` can be to gotmplfmt what gofumpt is to gofmt. It would apply rules
after gotmplfmt that leave a template rendering what it did, and check them
by the same comparison of parse trees. The rules always apply: no option
turns them off.

gotmplfmt already handles:

- spacing inside delimiters, and around `|`, `:=`, `=` and trim markers;
- indenting blocks, HTML and multi-line actions with tabs;
- turning CRLF into LF and ending the file with a newline.

It leaves everything below alone. The counts are for the 323 templates of
the faetools portfolio, after `Format`:

| Rule | Hits | Files |
| --- | ---: | ---: |
| `{{ else }}{{ if … }}…{{ end }}{{ end }}` becomes `{{ else if … }}…{{ end }}`, and likewise for `with` | 3 | 3 |
| Parentheses around a whole pipeline, as in `{{ if (eq .a .b) }}`, or doubled, go | 55 | 27 |
| Trim markers that trim nothing, such as `{{- end }}` right after `}}`, go | 108 | 60 |
| No blank line right inside a block, no run of blank lines and no whitespace at the end of a line, where a trim marker removes that whitespace or it is inside an action | 84 | 57 |
| An action longer than 100 characters breaks between its arguments, a `dict` one pair to a line | 65 | 31 |

`else if` and `else with` parse to the same tree as their long forms, so the
comparison already accepts that rewrite. The same holds for an action broken
across lines. gotmplfmt keeps a line break between arguments, but it joins
the stages of a pipeline back onto one line. Dropping parentheses needs the
comparison to treat a pipeline in parentheses as that pipeline. Whitespace a
trim marker removes, or inside an action, is in no text node, so the tidying
of text nodes does not reach it, but it renders in no format, text formats
included.

## Vet

More of what Hugo finds only when it renders, or never. Across modules,
`Vet` could report:

- deprecated functions and fields;
- `module.imports` that `go.mod` does not require;
- overrides of another module's templates. The portfolio has 6, all
  theme-docsy's own versions of a module's template, in the theme or its
  example site, so this one would need a way to mark an override as meant;
- names that two modules both define.

### Types

Types make a template check like Go code:

- **What dot is.** The kind of template says:
  - a page layout, such as `single.html`, `list.html` or `baseof.html`, gets a page;
  - a shortcode gets a shortcode with its page;
  - a render hook gets its context, such as a link's or a code block's;
  - a partial gets what its contract says.

  `with`, `range`, variables and pipelines carry the type on.
- **What dot has.** `hugo.gen.go` gains the methods of pages, sites and
  resources, and the types each function takes and returns, read from Hugo
  as its functions are. Vet reports a field or method that does not exist,
  as in `.Titel`, and a literal of the wrong type.
- **Unknown is silent.** Nothing is reported about a value with no known
  type, such as `.Params`, a `dict` or a function that returns `any`. A
  template that works raises nothing.
- **Known values.** A comparison of `.Kind` with a string that is not a page
  kind is reported.
- **Arguments.** Vet reports:
  - printf verbs that don't match the arguments;
  - a `dict` with an odd number of arguments or a repeated key;
  - `default` with its arguments swapped.

  The portfolio has none of these today.
- **Shadowing.** Vet reports a `:=` inside a block that declares again a
  variable read after the block, where `=` was likely meant.

### Hugo's version

`hugo.gen.go` is read from the Hugo `internal/hugo/go.mod` requires, moved by
hand. Until it moves, Vet takes a function a newer Hugo adds for one that
does not exist. The require could follow the Hugo devtool pins.

## Lint

Lint checks style that `Format` can't change by itself. Each check comes
with a fix where the fix keeps the output:

- **A variable declared and never read.** 51 in 47 files. Most are an unused
  range key, as in `range $k, $v := .Site.Menus`, where `range $v := …` says
  the same. The fix drops it.
- **An `if` with an empty then-branch.** `{{ if x }}{{ else }}y{{ end }}`
  becomes `{{ if not x }}y{{ end }}`. 2 in 2 files.

A comment, `{{/* tmplkit:ignore <check> */}}`, turns a check off where it
stands.

## Partial contracts

A partial can start with a comment that declares what it takes and what it
returns. Vet checks against it, and Doc renders it:

```
{{/*
card shows a summary of a page.

page    page.Page
size    int  optional
returns template.HTML
*/}}
```

Vet would check each call against the contract, along with the partial's own
use of what it is given. The portfolio calls partials by literal name 332
times in 138 files, and 58 of those calls pass a `dict`.

## Doc

A `go doc` for Hugo templates. It is a reference of each module's partials
and shortcodes, read from their contracts, per repository and across the
portfolio.

## HTML whitespace between tags

`Format` refuses whitespace that gotmplfmt adds or removes next to a tag,
though HTML often renders none of it, as between two block elements. Two of
the three faetools templates it refuses are refused for nothing more.
Knowing where HTML drops whitespace would let `Format` accept those changes.

## gotmplfmt in process

Should gotmplfmt export its formatter, `Format` could call it rather than
start a process for every round.
