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

## gotmplfmt

gotmplfmt's formatter is an internal package, so `Format` runs the binary,
which formats standard input to standard output. Tests run their fake
formatters in process; the tests of running gotmplfmt find the test binary
on PATH under that name, acting as a fake.
