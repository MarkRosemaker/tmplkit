---
tagline: gofmt, go vet and a linter for Hugo templates.
---

`tmplkit` is a Go package for whoever maintains Hugo modules, themes or sites and wants of their templates what Go gives
its code: one format, mistakes found before the site is built, and documentation read off the source.
[`hugorepo`](https://github.com/MarkRosemaker/hugorepo) runs it on a repository, with the modules Hugo resolves.

Hugo finds many mistakes in a template only when it renders it, or never. `tmplkit` reads the template instead, so it also
finds them where no page of the example site gets to.
