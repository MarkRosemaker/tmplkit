package tmplkit

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func layouts(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, src := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(src)}
	}

	return fsys
}

func TestVet(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		files   map[string]string
		imports []map[string]string
		want    []string
	}{
		{
			name: "what Hugo has",
			files: map[string]string{
				"home.html": `{{ strings.Contains "a" "b" }}{{ "b" | strings.Contains "a" }}{{ printf "%v" now }}` +
					`{{ time "2020-01-01" }}{{ site.Title }}{{ site.Params.x }}{{ page.Whatever }}{{ len . }}` +
					`{{ and 1 2 }}{{ return safeHTML . }}{{ (now).Year }}{{ $x := (strings.TrimSpace " a ") }}` +
					`{{ .Fn "x" }}{{ template "x" }}{{ return }}{{ hugo.Version.Compare "0.146" }}`,
			},
		},
		{
			name:  "a function Hugo does not have",
			files: map[string]string{"home.html": "{{ fooBar . }}\n{{ printf \"%v\" barFoo }}\n{{ quux.Baz }}"},
			want: []string{
				`home.html:1: [func] function "fooBar" is not defined`,
				`home.html:2: [func] function "barFoo" is not defined`,
				`home.html:3: [func] function "quux" is not defined`,
			},
		},
		{
			name:  "a namespace member Hugo does not have",
			files: map[string]string{"home.html": `{{ strings.Contians "a" "b" }}{{ site.Titel }}`},
			want: []string{
				`home.html:1: [func] site.Titel is not defined`,
				`home.html:1: [func] strings.Contians is not defined`,
			},
		},
		{
			name: "the wrong number of arguments",
			files: map[string]string{
				"home.html": "{{ strings.Contains \"a\" }}\n{{ printf }}\n{{ len . . }}\n{{ return strings.Contains \"a\" }}\n" +
					"{{ printf \"%v\" strings.Contains }}\n{{ \"a\" | strings.Contains \"b\" \"c\" }}\n{{ partial }}",
			},
			want: []string{
				`home.html:1: [args] strings.Contains takes 2 arguments, not 1`,
				`home.html:2: [args] printf takes at least 1 argument, not 0`,
				`home.html:3: [args] len takes 1 argument, not 2`,
				`home.html:4: [args] strings.Contains takes 2 arguments, not 1`,
				`home.html:5: [args] strings.Contains takes 2 arguments, not 0`,
				`home.html:6: [args] strings.Contains takes 2 arguments, not 3`,
				`home.html:7: [args] partial takes at least 1 argument, not 0`,
			},
		},
		{
			name: "partials that exist",
			files: map[string]string{
				"home.html": `{{ partial "own.html" . }}{{ partial "own" . }}{{ partial "OWN.html" . }}` +
					`{{ partial "legacy.html" . }}{{ partial "imported.html" . }}{{ partialCached "card.html" . }}` +
					`{{ partials.Include "inline.html" . }}{{ partials.IncludeCached "inline2" . . }}` +
					`{{ partial "opengraph.html" . }}{{ partial "_funcs/get-page-images" . }}{{ $name := "x" }}{{ partial $name . }}` +
					`{{ partial "partials/own.html" . }}{{ partial "data.json" . }}`,
				"_partials/own.html":     "own",
				"partials/legacy.html":   "legacy",
				"_partials/card.en.html": "card",
				"_partials/data.json":    "{}",
				"single.html":            `{{ define "_partials/inline.html" }}a{{ end }}{{ define "partials/inline2" }}b{{ end }}`,
				"_partials/a/b.html":     `{{ partial "./c.html" . }}{{ partial "../own.html" . }}`,
				"_partials/a/c.html":     "c",
				"partials/x/y.html":      `{{ partial "./z.html" . }}`,
				"partials/x/z.html":      "z",
			},
			imports: []map[string]string{{"_partials/imported.html": "imported"}},
		},
		{
			name: "partials that do not",
			files: map[string]string{
				"home.html": "{{ partial \"missing.html\" . }}\n{{ partial \"data.html\" . }}\n{{ $x := (partial \"nested\" .) }}\n" +
					"{{ partialCached \"gone\" . }}{{ partials.Include \"gone2\" . }}{{ partials.IncludeCached \"gone3\" . }}",
				"_partials/data.json": "{}",
				"_partials/a/b.html":  `{{ partial "./missing.html" . }}`,
				"shortcodes/s.html":   `{{ partial "./own.html" . }}`,
			},
			want: []string{
				`_partials/a/b.html:1: [partial] partial "./missing.html" is defined neither here, in a module imported, nor by Hugo`,
				`home.html:1: [partial] partial "missing.html" is defined neither here, in a module imported, nor by Hugo`,
				`home.html:2: [partial] partial "data.html" is defined neither here, in a module imported, nor by Hugo`,
				`home.html:3: [partial] partial "nested" is defined neither here, in a module imported, nor by Hugo`,
				`home.html:4: [partial] partial "gone" is defined neither here, in a module imported, nor by Hugo`,
				`home.html:4: [partial] partial "gone2" is defined neither here, in a module imported, nor by Hugo`,
				`home.html:4: [partial] partial "gone3" is defined neither here, in a module imported, nor by Hugo`,
			},
		},
		{
			name: "a partial templates.Exists asks for",
			files: map[string]string{
				"home.html": `{{ if templates.Exists "_partials/hook.html" }}{{ partial "hook.html" . }}{{ else }}{{ partial "hook" . }}{{ end }}` +
					`{{ with templates.Exists "partials/other.html" }}{{ $x := (partial "other.html" .) }}{{ end }}` +
					`{{ if templates.Exists (printf "partials/%s" .) }}{{ partial "any.html" . }}{{ end }}` +
					`{{ if templates.Exists "_partials/a.html" }}{{ if templates.Exists "_partials/b.html" }}{{ partial "a.html" . }}{{ end }}{{ end }}` +
					`{{ if templates.Exists }}{{ partial "none.html" . }}{{ end }}` +
					`{{ if templates.Exists "_partials/c.html" }}{{ end }}{{ partial "c.html" . }}`,
			},
			want: []string{
				`home.html:1: [partial] partial "c.html" is defined neither here, in a module imported, nor by Hugo`,
				`home.html:1: [args] templates.Exists takes 1 argument, not 0`,
			},
		},
		{
			name: "templates.Exists without an extension",
			files: map[string]string{
				"home.html": "{{ if templates.Exists \"head/csp\" }}{{ partial \"head/csp\" . }}{{ end }}\n" +
					"{{ templates.Exists \"partials/a\" }}{{ templates.Exists \"_partials/b\" }}{{ templates.Exists \"shortcodes/c\" }}\n" +
					"{{ templates.Exists \"_partials/d.html\" }}{{ templates.Exists .Name }}",
			},
			want: []string{
				`home.html:1: [exists] templates.Exists "head/csp" is always false: it takes a template's path with its extension, as "_partials/head/csp.html"`,
				`home.html:2: [exists] templates.Exists "_partials/b" is always false: it takes a template's path with its extension, as "_partials/b.html"`,
				`home.html:2: [exists] templates.Exists "partials/a" is always false: it takes a template's path with its extension, as "partials/a.html"`,
				`home.html:2: [exists] templates.Exists "shortcodes/c" is always false: it takes a template's path with its extension, as "shortcodes/c.html"`,
			},
		},
		{
			name: "inside every kind of node",
			files: map[string]string{
				"home.html": "{{ range fooA }}{{ fooB }}{{ else }}{{ fooC }}{{ end }}\n{{ with fooD }}{{ end }}\n" +
					"{{ template \"x\" fooE }}\n{{ block \"y\" . }}{{ fooF }}{{ end }}\n{{ (fooG).X }}",
			},
			want: []string{
				`home.html:1: [func] function "fooA" is not defined`,
				`home.html:1: [func] function "fooB" is not defined`,
				`home.html:1: [func] function "fooC" is not defined`,
				`home.html:2: [func] function "fooD" is not defined`,
				`home.html:3: [func] function "fooE" is not defined`,
				`home.html:4: [func] function "fooF" is not defined`,
				`home.html:5: [func] function "fooG" is not defined`,
			},
		},
		{
			name: "only the module's own templates, in order",
			files: map[string]string{
				"b.html":         "{{ fooB }}",
				"a.html":         "\n{{ fooA2 }}{{ fooA1 }}",
				".DS_Store":      "{{",
				".hidden/x.html": "{{",
			},
			imports: []map[string]string{{"c.html": "{{ fooC }}"}},
			want: []string{
				`a.html:2: [func] function "fooA1" is not defined`,
				`a.html:2: [func] function "fooA2" is not defined`,
				`b.html:1: [func] function "fooB" is not defined`,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var imports []Module
			for _, files := range tc.imports {
				imports = append(imports, Module{Path: "example.com/imported", Layouts: layouts(files)})
			}

			problems, err := Vet(Module{Path: "example.com/mod", Layouts: layouts(tc.files)}, imports...)
			if err != nil {
				t.Fatal(err)
			}

			var got []string
			for _, p := range problems {
				file, rest, _ := strings.Cut(p.String(), ": ")
				got = append(got, file+": ["+p.Check+"] "+rest)
			}

			if !slices.Equal(got, tc.want) {
				t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

func TestVetParseError(t *testing.T) {
	t.Parallel()

	ok := Module{Path: "example.com/ok", Layouts: layouts(map[string]string{"a.html": "a"})}
	broken := Module{Path: "example.com/broken", Layouts: layouts(map[string]string{"b.html": "{{ if }}"})}

	if _, err := Vet(broken); err == nil {
		t.Error("Vet took a template that does not parse")
	}

	if _, err := Vet(ok, broken); err == nil || !strings.Contains(err.Error(), "example.com/broken") {
		t.Errorf("Vet() = %v, want an error naming the imported module", err)
	}

	for _, fsys := range []fs.FS{brokenFS{layouts(map[string]string{"c.html": "c"}), "c.html"}, brokenFS{layouts(nil), "."}} {
		if _, err := Vet(Module{Path: "example.com/unreadable", Layouts: fsys}); err == nil {
			t.Errorf("Vet() read %s, which cannot be read", fsys.(brokenFS).bad)
		}
	}
}

// brokenFS fails to read bad.
type brokenFS struct {
	fstest.MapFS
	bad string
}

func (b brokenFS) ReadFile(name string) ([]byte, error) {
	if name == b.bad {
		return nil, fs.ErrPermission
	}

	return b.MapFS.ReadFile(name)
}

func (b brokenFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == b.bad {
		return nil, fs.ErrPermission
	}

	return b.MapFS.ReadDir(name)
}

// TestHugoTables: hugo.gen.go is read from the Hugo internal/hugo/go.mod requires.
func TestHugoTables(t *testing.T) {
	t.Parallel()

	mod, err := os.ReadFile("internal/hugo/go.mod")
	if err != nil {
		t.Fatal(err)
	}

	if want := "github.com/gohugoio/hugo " + hugoVersion + "\n"; !strings.Contains(string(mod), want) {
		t.Errorf("hugo.gen.go is from Hugo %s, but internal/hugo/go.mod requires another: run make hugo", hugoVersion)
	}
}
