package tmplkit

import (
	"strings"
	"testing"
)

func TestDoc(t *testing.T) {
	t.Parallel()

	ref, err := Doc(Module{Path: "example.com/mod", Layouts: layouts(map[string]string{
		"_partials/card.html":                "{{/*\ncard shows a summary of a page.\n\nIt links the page.\n\npage    page.Page\nsize    int  optional\nreturns template.HTML\n*/}}",
		"partials/a/b.html":                  "{{/* a/b shows *bold* text, as with _first, <b> & [x] via <https://example.com/_a> and body_class.\n- not a list\n1. not a list either\n\n. page.Page optional */}}",
		"partials/ab.en.html":                "{{/* ab takes nothing. */}}",
		"partials/Partials.html":             "{{/* partials collides with its section's heading. Its second\nsentence is no synopsis.\n\n. any\n*/}}",
		"partials/bare.html":                 "<b></b>",
		"partials/half.html":                 "{{/* half reads what it can.\n\nx int\nnot a declaration at all\nreturns string */}}{{ return .x }}",
		"_markup/render-link.html":           "{{/* render-link links.\n\n. hooks.LinkContext */}}",
		"_default/_markup/render-image.html": "<img>",
		"shortcodes/note.html":               "{{/* note notes, in a box.\n\n0 kind string optional\ntitle string\ninner template.HTML */}}",
		"_shortcodes/wrap.en.html":           "{{/* wrap wraps.\n\ninner template.HTML optional */}}",
		"shortcodes/blank.html":              "{{/* blank shows nothing. */}}",
	})})
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, tm := range ref.Templates {
		got = append(got, tm.Kind+" "+tm.Name+" "+tm.File)
	}

	if want := []string{
		"partial Partials partials/Partials.html",
		"partial a/b partials/a/b.html",
		"partial ab partials/ab.en.html",
		"partial bare partials/bare.html",
		"partial card _partials/card.html",
		"partial half partials/half.html",
		"shortcode blank shortcodes/blank.html",
		"shortcode note shortcodes/note.html",
		"shortcode wrap _shortcodes/wrap.en.html",
		"render hook render-image _default/_markup/render-image.html",
		"render hook render-link _markup/render-link.html",
	}; strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("templates:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	if ref.Module != "example.com/mod" {
		t.Errorf("module = %q", ref.Module)
	}

	card := ref.Templates[4]
	if want := "card shows a summary of a page.\n\nIt links the page."; card.Doc != want || !card.Contract {
		t.Errorf("card's doc = %q, contract %v; want %q", card.Doc, card.Contract, want)
	}

	if len(card.Params) != 2 || card.Params[1] != (Param{Name: "size", Type: "int", Optional: true}) || card.Returns != "template.HTML" {
		t.Errorf("card declares %+v, returns %q", card.Params, card.Returns)
	}

	if half := ref.Templates[5]; len(half.Params) != 1 || half.Returns != "string" {
		t.Errorf("half declares %+v, returns %q; want what Vet reads", half.Params, half.Returns)
	}

	if bare := ref.Templates[3]; bare.Contract || bare.Doc != "" {
		t.Errorf("bare has a contract %q", bare.Doc)
	}

	if note := ref.Templates[7]; len(note.Params) != 2 || note.Params[0] != (Param{Name: "kind", Type: "string", Optional: true, ByPosition: true}) ||
		note.Params[1] != (Param{Name: "title", Type: "string"}) || note.Inner != "template.HTML" || note.InnerOptional {
		t.Errorf("note declares %+v, inner %q, optional %v", note.Params, note.Inner, note.InnerOptional)
	}

	want := "# Reference\n" +
		"\n" +
		"The partials, shortcodes and render hooks of `example.com/mod`, as their contracts document them.\n" +
		"\n" +
		"## Partials\n" +
		"\n" +
		"- [Partials](#partials-1) collides with its section's heading.\n" +
		"- [a/b](#ab) shows \\*bold\\* text, as with \\_first, \\<b\\> \\& \\[x\\] via <https://example.com/_a> and body_class.\n" +
		"- [ab](#ab-1) takes nothing.\n" +
		"- [bare](#bare)\n" +
		"- [card](#card) shows a summary of a page.\n" +
		"- [half](#half) reads what it can.\n" +
		"\n" +
		"### Partials\n" +
		"\n" +
		"partials collides with its section's heading. Its second\n" +
		"sentence is no synopsis.\n" +
		"\n" +
		"Takes `any` as its dot.\n" +
		"\n" +
		"Defined in [`layouts/partials/Partials.html`](../../layouts/partials/Partials.html).\n" +
		"\n" +
		"### a/b\n" +
		"\n" +
		"a/b shows \\*bold\\* text, as with \\_first, \\<b\\> \\& \\[x\\] via <https://example.com/_a> and body_class.\n" +
		"\\- not a list\n" +
		"1\\. not a list either\n" +
		"\n" +
		"Takes `page.Page` as its dot, or nothing.\n" +
		"\n" +
		"Defined in [`layouts/partials/a/b.html`](../../layouts/partials/a/b.html).\n" +
		"\n" +
		"### ab\n" +
		"\n" +
		"ab takes nothing.\n" +
		"\n" +
		"Takes nothing.\n" +
		"\n" +
		"Defined in [`layouts/partials/ab.en.html`](../../layouts/partials/ab.en.html).\n" +
		"\n" +
		"### bare\n" +
		"\n" +
		"It has no contract.\n" +
		"\n" +
		"Defined in [`layouts/partials/bare.html`](../../layouts/partials/bare.html).\n" +
		"\n" +
		"### card\n" +
		"\n" +
		"card shows a summary of a page.\n" +
		"\n" +
		"It links the page.\n" +
		"\n" +
		"| Parameter | Type |\n" +
		"| --- | --- |\n" +
		"| `page` | `page.Page` |\n" +
		"| `size` | `int`, optional |\n" +
		"\n" +
		"Returns `template.HTML`.\n" +
		"\n" +
		"Defined in [`layouts/_partials/card.html`](../../layouts/_partials/card.html).\n" +
		"\n" +
		"### half\n" +
		"\n" +
		"half reads what it can.\n" +
		"\n" +
		"| Parameter | Type |\n" +
		"| --- | --- |\n" +
		"| `x` | `int` |\n" +
		"\n" +
		"Returns `string`.\n" +
		"\n" +
		"Defined in [`layouts/partials/half.html`](../../layouts/partials/half.html).\n" +
		"\n" +
		"## Shortcodes\n" +
		"\n" +
		"- [blank](#blank) shows nothing.\n" +
		"- [note](#note) notes, in a box.\n" +
		"- [wrap](#wrap) wraps.\n" +
		"\n" +
		"### blank\n" +
		"\n" +
		"blank shows nothing.\n" +
		"\n" +
		"Takes nothing.\n" +
		"\n" +
		"Defined in [`layouts/shortcodes/blank.html`](../../layouts/shortcodes/blank.html).\n" +
		"\n" +
		"### note\n" +
		"\n" +
		"note notes, in a box.\n" +
		"\n" +
		"| Parameter | Position | Type |\n" +
		"| --- | --- | --- |\n" +
		"| `kind` | 0 | `string`, optional |\n" +
		"| `title` | | `string` |\n" +
		"\n" +
		"Takes `template.HTML` between its tags.\n" +
		"\n" +
		"Defined in [`layouts/shortcodes/note.html`](../../layouts/shortcodes/note.html).\n" +
		"\n" +
		"### wrap\n" +
		"\n" +
		"wrap wraps.\n" +
		"\n" +
		"Takes `template.HTML` between its tags, or nothing.\n" +
		"\n" +
		"Defined in [`layouts/_shortcodes/wrap.en.html`](../../layouts/_shortcodes/wrap.en.html).\n" +
		"\n" +
		"## Render hooks\n" +
		"\n" +
		"- [render-image](#render-image)\n" +
		"- [render-link](#render-link) links.\n" +
		"\n" +
		"### render-image\n" +
		"\n" +
		"It has no contract.\n" +
		"\n" +
		"Defined in [`layouts/_default/_markup/render-image.html`](../../layouts/_default/_markup/render-image.html).\n" +
		"\n" +
		"### render-link\n" +
		"\n" +
		"render-link links.\n" +
		"\n" +
		"Takes `hooks.LinkContext` as its dot.\n" +
		"\n" +
		"Defined in [`layouts/_markup/render-link.html`](../../layouts/_markup/render-link.html).\n"

	if got := string(ref.Markdown("docs/api")); got != want {
		t.Errorf("Markdown:\n%s\nwant:\n%s", got, want)
	}

	for dir, link := range map[string]string{"docs": "(../layouts/", ".": "(layouts/", "": "(layouts/"} {
		if md := string(ref.Markdown(dir)); !strings.Contains(md, "[`layouts/partials/a/b.html`]"+link+"partials/a/b.html)") {
			t.Errorf("Markdown(%q) links a/b otherwise:\n%s", dir, md)
		}
	}
}

func TestDocNone(t *testing.T) {
	t.Parallel()

	ref, err := Doc(Module{Path: "example.com/none", Layouts: layouts(map[string]string{"home.html": "x"})})
	if err != nil {
		t.Fatal(err)
	}

	want := "# Reference\n\nThe partials, shortcodes and render hooks of `example.com/none`, as their contracts document them.\n\nIt has none.\n"
	if got := string(ref.Markdown("docs")); got != want {
		t.Errorf("Markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestDocParseError(t *testing.T) {
	t.Parallel()

	if _, err := Doc(Module{Path: "example.com/broken", Layouts: layouts(map[string]string{"partials/b.html": "{{ if }}"})}); err == nil {
		t.Error("Doc took a template that does not parse")
	}
}

func TestDocPartialsAlone(t *testing.T) {
	t.Parallel()

	ref, err := Doc(Module{Path: "example.com/solo", Layouts: layouts(map[string]string{"partials/solo.html": "{{/* solo stands alone. */}}"})})
	if err != nil {
		t.Fatal(err)
	}

	want := "# Reference\n" +
		"\n" +
		"The partials, shortcodes and render hooks of `example.com/solo`, as their contracts document them.\n" +
		"\n" +
		"## Partials\n" +
		"\n" +
		"- [solo](#solo) stands alone.\n" +
		"\n" +
		"### solo\n" +
		"\n" +
		"solo stands alone.\n" +
		"\n" +
		"Takes nothing.\n" +
		"\n" +
		"Defined in [`layouts/partials/solo.html`](../layouts/partials/solo.html).\n"
	if got := string(ref.Markdown("docs")); got != want {
		t.Errorf("Markdown:\n%s\nwant:\n%s", got, want)
	}
}
