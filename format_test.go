package tmplkit

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// formatFake formats src, a file named name, with the fake gotmplfmt named
// fake, run in this process.
func formatFake(t *testing.T, fake, name, src string) (string, error) {
	t.Helper()

	f := fakes[fake]
	out, err := format(t.Context(), name, []byte(src), func(_ context.Context, b []byte) ([]byte, error) {
		return []byte(f(string(b))), nil
	})

	return string(out), err
}

func TestFormat(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, fake, file, src, want string
	}{
		{"unchanged", "same", "a.html", "<p>{{ .x }}</p>", "<p>{{ .x }}</p>"},
		{
			"markup reindented", "indent", "a.html",
			"<ul>\n  <li>{{ .x }}</li>\n</ul>", "<ul>\n\t<li>{{ .x }}</li>\n</ul>",
		},
		{
			"actions split apart", "split", "a.html",
			"{{ if .x }}{{ .y }}{{ end }}", "{{ if .x }}\n{{- .y }}\n{{- end }}",
		},
		{
			"actions split apart in text", "split", "a.txt",
			"{{ if .x }}{{ .y }}{{ end }}", "{{ if .x }}\n{{- .y }}\n{{- end }}",
		},
		{
			"else", "split", "a.html",
			"{{ if .x }}a{{ else }}{{ .y }}{{ end }}", "{{ if .x }}a{{ else }}\n{{- .y }}\n{{- end }}",
		},
		{
			"range and with", "split", "a.html",
			"{{ range .x }}{{ with .y }}{{ . }}{{ end }}{{ end }}",
			"{{ range .x }}\n{{- with .y }}\n{{- . }}\n{{- end }}\n{{- end }}",
		},
		{
			"define", "split", "a.html",
			`{{ define "a" }}{{ .x }}{{ end }}`, "{{ define \"a\" }}\n{{- .x }}\n{{- end }}",
		},
		{
			"text moved off an action", "wrap", "a.html",
			"<p>{{ .x }}</p>", "<p>\n{{- .x -}}\n</p>",
		},
		{
			"text moved off an action without spaces", "wrap", "a.html",
			"<p>{{.x}}</p>", "<p>\n{{- .x -}}\n</p>",
		},
		{
			"comment between actions", "split", "a.html",
			"{{ .x }}{{/* c */}}{{ .y }}", "{{ .x }}\n{{- /* c */}}\n{{- .y }}",
		},
		{
			"trimmed already", "split", "a.html",
			"{{ .x -}}{{ .y }}", "{{ .x -}}\n{{ .y }}",
		},
		{
			"pre between actions", "split", "a.html",
			"<pre>{{ .x }}{{ .y }}</pre>", "<pre>{{ .x }}\n{{- .y }}</pre>",
		},
		{
			"text moved off both actions", "wrap", "a.html",
			"{{ .x }}<b>{{ .y }}", "{{ .x -}}\n<b>\n{{- .y }}",
		},
		{
			"text around a comment", "comment-lines", "a.html",
			"a{{/* c */}}b", "a\n{{- /* c */ -}}\nb",
		},
		{
			"pre start tag reindented", "indent", "a.html",
			"<pre\n  class=\"x\">a</pre>", "<pre\n\tclass=\"x\">a</pre>",
		},
		{"whitespace after the last action", "eol", "a.html", "{{ .x }}", "{{ .x -}}\n"},
		{
			"blank lines inside a block", "same", "a.html",
			"<div>\n{{ if .x }}\n\n\t<p>a</p>\n\n{{ else }}\n\n\t<p>b</p>\n\n{{ end }}\n</div>",
			"<div>\n{{ if .x }}\n\t<p>a</p>\n{{ else }}\n\t<p>b</p>\n{{ end }}\n</div>",
		},
		{
			"blank lines inside range and with", "same", "a.html",
			"{{ range .x }}\n\n{{ with .y }}\n\n<p>a</p>\n\n{{ end }}\n\n{{ end }}",
			"{{ range .x }}\n{{ with .y }}\n<p>a</p>\n{{ end }}\n{{ end }}",
		},
		{
			"blank lines inside a define", "same", "a.html",
			"{{ define \"main\" }}\n\n<p>a</p>\n\n{{ end }}", "{{ define \"main\" }}\n<p>a</p>\n{{ end }}",
		},
		{
			"blank lines inside an indented block", "same", "a.html",
			"<div>\n\t{{ if .x }}\n\n\t\t<p>a</p>\n\n\t{{ end }}\n</div>", "<div>\n\t{{ if .x }}\n\t\t<p>a</p>\n\t{{ end }}\n</div>",
		},
		{"blank lines alone in a block", "same", "a.html", "{{ if .x }}\n\n\n{{ end }}", "{{ if .x }}\n{{ end }}"},
		{
			"blank lines outside a block", "same", "a.html",
			"\n\n<p>a</p>\n\n<p>b</p>\n\n", "\n\n<p>a</p>\n\n<p>b</p>\n\n",
		},
		{"runs of blank lines", "same", "a.xml", "<a>\n\n\n\n<b/>\n\t\n \n</a>", "<a>\n\n<b/>\n\n</a>"},
		{"trailing whitespace", "same", "a.html", "<p>a</p>  \n{{ .x }}\t\n<p>b</p>", "<p>a</p>\n{{ .x }}\n<p>b</p>"},
		{"trimmed text in a block", "same", "a.html", "{{ if .x -}}\n\n<p>a</p>{{ end }}", "{{ if .x -}}\n\n<p>a</p>{{ end }}"},
		{
			"blank lines in pre", "same", "a.html",
			"{{ if .x }}<pre>\n\n\n\na  \n\n</pre>{{ end }}", "{{ if .x }}<pre>\n\n\n\na  \n\n</pre>{{ end }}",
		},
		{
			"blank lines around pre", "same", "a.html",
			"{{ if .x }}\n\n<pre>a  \n</pre>\n\n{{ end }}", "{{ if .x }}\n<pre>a  \n</pre>\n{{ end }}",
		},
		{
			"pre in a branch", "same", "a.html",
			"{{ if .x }}<pre>{{ else }}<pre>{{ end }}a  \n</pre>  \n", "{{ if .x }}<pre>{{ else }}<pre>{{ end }}a  \n</pre>\n",
		},
		{
			"blank lines between actions in a block", "same", "a.html",
			"{{ if .x }}\n{{ .y }}\n\n<p>a</p>\n\n{{ .z }}\n{{ end }}", "{{ if .x }}\n{{ .y }}\n\n<p>a</p>\n\n{{ .z }}\n{{ end }}",
		},
		{
			"pre opened in the if branch only", "same", "a.html",
			"{{ if .x }}<pre>{{ else }}b  \nc{{ end }}</pre>", "{{ if .x }}<pre>{{ else }}b\nc{{ end }}</pre>",
		},
		{
			"pre opened in the else branch only", "same", "a.html",
			"{{ if .x }}<pre>{{ else }}<div>{{ end }}a  \n</pre>", "{{ if .x }}<pre>{{ else }}<div>{{ end }}a  \n</pre>",
		},
		{
			"pre left open in another define", "same", "a.html",
			"{{ define \"a\" }}<pre>{{ end }}{{ define \"b\" }}a  \nb{{ end }}", "{{ define \"a\" }}<pre>{{ end }}{{ define \"b\" }}a\nb{{ end }}",
		},
		{"blank lines in text", "same", "a.txt", "{{ if .x }}\n\na  \n\n\n\nb\n\n{{ end }}", "{{ if .x }}\n\na  \n\n\n\nb\n\n{{ end }}"},
		{"not a template", "garble", "a.json", "{{ .x }}", "{{ .x }}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := formatFake(t, tc.fake, tc.file, tc.src)
			if err != nil {
				t.Fatal(err)
			}

			if got != tc.want {
				t.Fatalf("got\n%s\nwant\n%s", got, tc.want)
			}

			again, err := formatFake(t, tc.fake, tc.file, got)
			if err != nil {
				t.Fatal(err)
			}

			if again != got {
				t.Fatalf("formatting again gave\n%s", again)
			}
		})
	}
}

func TestFormatError(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, fake, file, src, err string
	}{
		{
			"words split", "break-tags", "a.html", "<noscript><iframe></iframe></noscript>",
			`a.html:1: formatting would render "<noscript><iframe></iframe></noscript>" as "<noscript><iframe>\n</iframe>\n</noscript>"`,
		},
		{
			"whitespace removed", "lstrip", "a.html", "{{ .x }}  <li>",
			`a.html:1: formatting would render "  <li>" as "<li>"`,
		},
		{
			"text reindented", "indent", "a.txt", "a\n  b",
			`a.txt:2: formatting would render "a\n  b" as "a\n\tb"`,
		},
		{
			"pre reindented", "indent", "a.html", "<pre>\n  a</pre>",
			`a.html:2: formatting would render "<pre>\n  a</pre>" as "<pre>\n\ta</pre>"`,
		},
		{
			"pre reindented after what may be", "indent", "a.html",
			"<ul>\n  <li>a</li>\n  <li>b</li>\n</ul>\n<pre>\n  a</pre>",
			`a.html:6: formatting would render ">b</li>\n</ul>\n<pre>\n  a</pre>" as ">b</li>\n</ul>\n<pre>\n\ta</pre>"`,
		},
		{
			"whitespace added after what may be", "indent-break", "a.html", "<ul>\n  <li>a</li>\n  <li><a></a></li>\n</ul>",
			`a.html:3: formatting would render "<li>a</li>\n  <li><a></a></li>\n</ul>" as "\t<li>a</li>\n\t<li><a>\n</a></li>\n</ul>"`,
		},
		{
			"a long change", "indent", "a.txt", "a\n  " + strings.Repeat("b\n  ", 100),
			`a.txt:2: formatting would render "a\n  ` + strings.Repeat(`b\n  `, 19) + `b\n" as "a\n\t` + strings.Repeat(`b\n\t`, 26) + `b"`,
		},
		{
			"pre with an action in its start tag reindented", "indent", "a.html", "<pre class=\"{{ .x }}\">\n  a</pre>",
			`a.html:2: formatting would render "\">\n  a</pre>" as "\">\n\ta</pre>"`,
		},
		{
			"whitespace added inside pre", "pre-newline", "a.html", "{{ .x }}<pre>a</pre>",
			`a.html:1: formatting would render "<pre>a</pre>" as "<pre>\na</pre>"`,
		},
		{
			"pre cut short", "unclose", "a.html", "<pre>a</pre>b",
			`a.html:1: formatting would render "<pre>a</pre>b" as "<pre>a"`,
		},
		{
			"whitespace before an action removed", "rstrip", "a.html", "{{ .x }}a {{ .y }}",
			`a.html:1: formatting would render "a " as "a"`,
		},
		{
			"text moved off the last action", "around-a", "a.html", "{{ .x }}a",
			`a.html:1: formatting would render "a" as "\na\n"`,
		},
		{
			"first of two changes", "rename", "a.html", "{{ .x }}\n{{ .x }}",
			`a.html:1: formatting would render "{{.x}}" as "{{.y}}"`,
		},
		{
			"whitespace at the start", "lead", "a.html", "<p>",
			`a.html:1: formatting would render "<p>" as "\n<p>"`,
		},
		{
			"whitespace at the end", "trail", "a.html", "{{ .x }}</p>",
			`a.html:1: formatting would render "</p>" as "</p>\n"`,
		},
		{
			"action changed", "rename", "a.html", "<p>\n{{ .x }}",
			`a.html:2: formatting would render "{{.x}}" as "{{.y}}"`,
		},
		{
			"branch changed", "rename", "a.html", "{{ if .x }}a{{ end }}",
			`a.html:1: formatting would render ".x" as ".y"`,
		},
		{
			"template removed", "undefine", "a.html", `{{ define "a" }}x{{ end }}`,
			`a.html:1: formatting would render "{{define \"a\"}}" as ""`,
		},
		{
			"template added", "define", "a.html", "{{ .x }}",
			`a.html:1: formatting would render "" as "{{define \"b\"}}"`,
		},
		{
			"whitespace between actions removed", "join", "a.html", "{{ .x }} {{ .y }}",
			`a.html:1: formatting would render " " as ""`,
		},
		{
			"node replaced", "wrap-if", "a.html", "{{ .x }}",
			`a.html:1: formatting would render "{{.x}}" as "{{if .x}}{{end}}"`,
		},
		{
			"node added", "append", "a.html", "{{ .x }}",
			`a.html:1: formatting would render "" as "{{.z}}"`,
		},
		{
			"node removed", "cut", "a.html", "{{ .x }}\n{{ .y }}",
			`a.html:2: formatting would render "{{.y}}" as ""`,
		},
		{
			"pre renamed", "unpre", "a.html", "<pre>a</pre>",
			`a.html:1: formatting would render "<pre>a</pre>" as "<div>a</div>"`,
		},
		{
			"never settles", "untrim", "a.html", "{{ .x }}{{ .y }}",
			"a.html: gotmplfmt still adds whitespace after 8 rounds of trim markers",
		},
		{
			"output does not parse", "garble", "a.html", "{{ .x }}",
			"gotmplfmt wrote a template that does not parse: template: a.html:1: missing value for if",
		},
		{"template does not parse", "same", "a.html", "{{ if .x }}", "template: a.html:1: unexpected EOF"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := formatFake(t, tc.fake, tc.file, tc.src)
			if err == nil {
				t.Fatalf("got\n%s\nwant an error", got)
			}

			if err.Error() != tc.err {
				t.Fatalf("got error\n  %s\nwant\n  %s", err, tc.err)
			}
		})
	}
}

func TestFormatOutputError(t *testing.T) {
	t.Parallel()

	_, err := formatFake(t, "lstrip", "a.html", "{{ .x }}  <li>")

	if oe, ok := errors.AsType[*OutputError](err); !ok || oe.Name != "a.html" || oe.Line != 1 {
		t.Fatalf("got %#v", err)
	}
}

// TestFormatRunsGotmplfmt runs the fake gotmplfmt on PATH, as Format runs
// gotmplfmt.
func TestFormatRunsGotmplfmt(t *testing.T) {
	t.Setenv(fakeEnv, "split")

	got, err := Format(t.Context(), "a.html", []byte("{{ if .x }}{{ .y }}{{ end }}"))
	if err != nil {
		t.Fatal(err)
	}

	if want := "{{ if .x }}\n{{- .y }}\n{{- end }}"; string(got) != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestFormatGotmplfmtFails(t *testing.T) {
	t.Setenv(fakeEnv, "fail")

	if _, err := Format(t.Context(), "a.html", []byte("{{ .x }}")); err == nil ||
		err.Error() != "gotmplfmt: exit status 1: boom" {
		t.Fatalf("got %v", err)
	}
}

func TestFormatNoGotmplfmt(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	if _, err := Format(t.Context(), "a.html", []byte("{{ .x }}")); err == nil ||
		!strings.Contains(err.Error(), "executable file not found") {
		t.Fatalf("got %v", err)
	}
}

func TestFormats(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]bool{
		"a.html": true, "a.HTM": true, "feed.rss": true, "robots.txt": true,
		"index.json": false, "a.js": false, "Makefile": false,
	} {
		if got := Formats(name); got != want {
			t.Errorf("Formats(%q) = %v, want %v", name, got, want)
		}
	}
}
