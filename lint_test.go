package tmplkit

import (
	"slices"
	"strings"
	"testing"
)

func TestLint(t *testing.T) {
	t.Parallel()

	problems, err := Lint(Module{Path: "example.com/mod", Layouts: layouts(map[string]string{
		"_partials/card.html":                           "{{/*\ncard shows a page.\n\n. page.Page\n*/}}",
		"_partials/img/alt.html":                        "{{ return .Alt }}",
		"partials/legacy.html":                          "\n{{/* This partial is documented in prose. */}}",
		"partials/Card2.en.html":                        "{{/* card2 shows a page. */}}",
		"_partials/data.json":                           "{{/* data returns data.\n\nreturns any */}}{{ return 1 }}",
		"_partials/empty.html":                          "",
		"_partials/later.html":                          "x{{/* later x. */}}",
		"_partials/blank.html":                          "{{/* */}}",
		"_markup/render-link.html":                      "{{/* render-link links.\n\n. hooks.LinkContext\n*/}}",
		"_markup/render-heading.html":                   "{{- /* render-heading heads.\n\n. hooks.HeadingContext\n*/ -}}",
		"_default/_markup/render-image.html":            "<img>",
		"blog/_markup/render-codeblock-mermaid.rss.xml": "{{/* render-codeblock-mermaid draws. \n\n. hooks.CodeblockContext */}}",
		"blog/_markup/render-codeblock-chem.html":       "{{/* render-codeblock draws. */}}",
		"_markup/render-foo.html":                       "foo",
		"_markup/notrender.html":                        "x",
		"_markup/link.html":                             "x",
		"render-link.html":                              "x",
		"home.html":                                     "x",
		"shortcodes/x.html":                             "x",
		"_shortcodes/spotify/track.html":                "{{- /* spotify/track embeds a track.\n\n0 id string\n*/ -}}",
		"shortcodes/note.en.html":                       "{{/* Note shows a note. */}}",
		"_shortcodes/tip.html":                          "{{/* A tip. */}}",
		".hidden/x.html":                                "{{",
	})})
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, p := range problems {
		got = append(got, "["+p.Check+"] "+p.String())
	}

	want := []string{
		`[doc] _default/_markup/render-image.html:1: render hook render-image has no contract: start it with a comment whose first word is render-image`,
		`[doc] _partials/blank.html:1: partial blank starts with a comment that is no contract: its first word must be blank`,
		`[doc] _partials/empty.html:1: partial empty has no contract: start it with a comment whose first word is empty`,
		`[doc] _partials/img/alt.html:1: partial img/alt has no contract: start it with a comment whose first word is img/alt`,
		`[doc] _partials/later.html:1: partial later has no contract: start it with a comment whose first word is later`,
		`[doc] _shortcodes/tip.html:1: shortcode tip starts with a comment that is no contract: its first word must be tip`,
		`[doc] blog/_markup/render-codeblock-chem.html:1: render hook render-codeblock-chem starts with a comment that is no contract: its first word must be render-codeblock-chem`,
		`[doc] partials/legacy.html:2: partial legacy starts with a comment that is no contract: its first word must be legacy`,
		`[doc] shortcodes/x.html:1: shortcode x has no contract: start it with a comment whose first word is x`,
	}

	if !slices.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestLintParseError(t *testing.T) {
	t.Parallel()

	if _, err := Lint(Module{Path: "example.com/broken", Layouts: layouts(map[string]string{"b.html": "{{ if }}"})}); err == nil {
		t.Error("Lint took a template that does not parse")
	}
}
