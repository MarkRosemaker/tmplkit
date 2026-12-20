# Roadmap

Work not yet done in this module.

## Vet

A `go vet` for Hugo templates: deprecated functions and fields, partials
called but defined in no module imported, `module.imports` that `go.mod`
does not require, overrides of another module's templates, and names two
modules both define.

## Doc

A `go doc` for Hugo templates: a reference of each module's partials and
shortcodes, what they take and what they return, read from a typed comment at
the head of each template, per repository and across the portfolio.

## HTML whitespace between tags

`Format` refuses whitespace that gotmplfmt adds or removes next to a tag,
though HTML often renders none of it, as between two block elements. Two of
the three faetools templates it refuses are refused for nothing more.
Knowing where HTML drops whitespace would let `Format` accept those changes.

## gotmplfmt in process

Should gotmplfmt export its formatter, `Format` could call it rather than
start a process for every round.
