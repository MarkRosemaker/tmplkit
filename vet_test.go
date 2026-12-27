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
		content map[string]string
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
		{
			name: "partials that keep their contracts",
			files: map[string]string{
				"_partials/card.html": "{{/*\ncard shows a summary of a page.\n\nIt takes a size.\n\npage    page.Page\n" +
					"size    int  optional\nreturns template.HTML\n*/}}\n" +
					`{{ $s := .size | default 3 }}{{ with .page }}{{ .Title }}{{ isset . "x" }}{{ end }}{{ if isset . "size" }}{{ end }}` +
					`{{ index $ "page" }}{{ index .page "x" }}{{ index $s "x" }}{{ $s.y }}{{ $.page }}{{ return "x" }}`,
				"_partials/one.html":     "{{- /* one renders a page.\n\n. page.Page\n*/ -}}{{ .Title }}{{ .Whatever }}",
				"partials/plain.html":    "{{/* plain.html takes nothing and returns nothing. */}}plain",
				"_partials/prose.html":   "{{/* This partial is documented in prose.\n\nIt reads .anything */}}{{ .anything }}{{ return }}",
				"_partials/nothing.html": "{{/* */}}{{ .anything }}",
				"_partials/later.html":   "x{{/* later x.\n\nzzz */}}{{ .anything }}",
				"_partials/empty.html":   "",
				"_partials/many.html":    "{{/* many x.\n\nm1 map[string]any\nm2 []string\nm3 *page.Page\nm4 map[string][]any optional */}}{{ .m1 }}",
				"home.html": `{{ $ctx := dict }}{{ $k := "page" }}{{ partial "card" (dict "page" . "size" 3) }}{{ partial "card" (dict "page" .) }}` +
					`{{ partial "one" . }}{{ partial "plain" . }}{{ partial "prose" "x" }}{{ partial "card" $ctx }}{{ partial "card" . }}` +
					`{{ partial "card" (dict "page" . "size") }}{{ partial "card" (dict $k .) }}{{ . | partial "card" }}` +
					`{{ partial "card" (dict "size" 1 | merge $ctx) }}{{ partial "one" (dict "x" 1) }}{{ partials.Include "card" (dict "page" .) }}` +
					`{{ partial "card" ($x := dict) }}{{ partial "card" (merge $ctx $ctx) }}{{ partial "nothing" (dict "x" 1) }}{{ partial "empty" }}{{ partial "card" (print "a" "b") }}{{ partial "card" (dict "size") }}`,
			},
		},
		{
			name: "contracts Vet cannot read",
			files: map[string]string{
				"_partials/bad.html": "\n\n{{- /*\nbad has bad lines.\n\na\nb strng\nc int maybe\nd int\nd string\n. page.Page\nreturns\n" +
					"returns string optional\ne [3]int\nf chan int\ng a.b.c\nh func()\ni map[strng]int\nj []strng\nk *strng\nl map[string]strng\nm x[\n*/ -}}" +
					"{{ .zzz }}",
				"_partials/dot.html":     "{{/* dot x.\n\n. any\ne int\n*/}}",
				"_partials/returns.html": "{{/* returns x.\n\nreturns string\nreturns int\n*/}}{{ return 1 }}",
				"home.html":              `{{ partial "bad" (dict "zzz" 1) }}`,
			},
			imports: []map[string]string{{"_partials/imported.html": "{{/* imported x.\n\nbroken */}}"}},
			want: []string{
				`_partials/bad.html:6: [contract] "a" declares neither "name type", "name type optional" nor "returns type"`,
				`_partials/bad.html:7: [contract] the contract gives b the type "strng", which is not a type`,
				`_partials/bad.html:8: [contract] "c int maybe" declares neither "name type", "name type optional" nor "returns type"`,
				`_partials/bad.html:10: [contract] the contract declares d twice`,
				`_partials/bad.html:11: [contract] the contract declares both . and parameters by name`,
				`_partials/bad.html:12: [contract] "returns" declares neither "name type", "name type optional" nor "returns type"`,
				`_partials/bad.html:13: [contract] "returns string optional" declares neither "name type", "name type optional" nor "returns type"`,
				`_partials/bad.html:14: [contract] the contract gives e the type "[3]int", which is not a type`,
				`_partials/bad.html:15: [contract] "f chan int" declares neither "name type", "name type optional" nor "returns type"`,
				`_partials/bad.html:16: [contract] the contract gives g the type "a.b.c", which is not a type`,
				`_partials/bad.html:17: [contract] the contract gives h the type "func()", which is not a type`,
				`_partials/bad.html:18: [contract] the contract gives i the type "map[strng]int", which is not a type`,
				`_partials/bad.html:19: [contract] the contract gives j the type "[]strng", which is not a type`,
				`_partials/bad.html:20: [contract] the contract gives k the type "*strng", which is not a type`,
				`_partials/bad.html:21: [contract] the contract gives l the type "map[string]strng", which is not a type`,
				`_partials/bad.html:22: [contract] the contract gives m the type "x[", which is not a type`,
				`_partials/dot.html:4: [contract] the contract declares both . and parameters by name`,
				`_partials/returns.html:4: [contract] the contract declares returns twice`,
			},
		},
		{
			name: "a partial against its contract",
			files: map[string]string{
				"_partials/p.html": "\n{{/*\np reads.\n\npage page.Page\nreturns string\n*/}}\n" +
					"{{ .page }}{{ .sise }}\n" +
					"{{ $.other }}{{ with .page }}{{ .Title }}{{ $.third }}{{ else }}{{ .fourth }}{{ end }}\n" +
					"{{ range .page.Pages }}{{ .x }}{{ else }}{{ .fifth }}{{ end }}\n" +
					"{{ if .sixth }}{{ .seventh }}{{ else }}{{ .eighth }}{{ end }}\n" +
					`{{ index . "ninth" }}{{ isset $ "tenth" }}{{ index . .page }}{{ index }}` + "\n" +
					"{{ template \"t\" .eleventh }}{{ (.twelfth).X }}{{ printf \"%v\" (.thirteenth) }}{{ $.page.fourteenth }}{{ $ }}{{ template \"t\" }}{{ index $ }}\n" +
					"{{ with .wpipe }}{{ end }}{{ range .rpipe }}{{ end }}",
				"_partials/r.html": "{{/* r returns.\n\n. any\n*/}}{{ .anything }}\n{{ if . }}{{ return 1 }}{{ end }}",
				"_partials/q.html": "{{/* q returns.\n\nx int\n*/}}\n{{ return .x }}\n{{ return 2 }}",
			},
			imports: []map[string]string{{"_partials/i.html": "{{/* i x.\n\nreturns string\n*/}}{{ .x }}"}},
			want: []string{
				`_partials/p.html:6: [contract] the contract declares returns string, but the partial has no return`,
				`_partials/p.html:8: [contract] the partial reads "sise", which its contract does not declare`,
				`_partials/p.html:9: [contract] the partial reads "fourth", which its contract does not declare`,
				`_partials/p.html:9: [contract] the partial reads "other", which its contract does not declare`,
				`_partials/p.html:9: [contract] the partial reads "third", which its contract does not declare`,
				`_partials/p.html:10: [contract] the partial reads "fifth", which its contract does not declare`,
				`_partials/p.html:11: [contract] the partial reads "eighth", which its contract does not declare`,
				`_partials/p.html:11: [contract] the partial reads "seventh", which its contract does not declare`,
				`_partials/p.html:11: [contract] the partial reads "sixth", which its contract does not declare`,
				`_partials/p.html:12: [args] index takes at least 1 argument, not 0`,
				`_partials/p.html:12: [contract] the partial reads "ninth", which its contract does not declare`,
				`_partials/p.html:12: [contract] the partial reads "tenth", which its contract does not declare`,
				`_partials/p.html:13: [contract] the partial reads "eleventh", which its contract does not declare`,
				`_partials/p.html:13: [contract] the partial reads "thirteenth", which its contract does not declare`,
				`_partials/p.html:13: [contract] the partial reads "twelfth", which its contract does not declare`,
				`_partials/p.html:14: [contract] the partial reads "rpipe", which its contract does not declare`,
				`_partials/p.html:14: [contract] the partial reads "wpipe", which its contract does not declare`,
				`_partials/q.html:5: [contract] the partial returns a value, which its contract does not declare`,
				`_partials/r.html:5: [contract] the partial returns a value, which its contract does not declare`,
			},
		},
		{
			name: "render hooks against their contracts",
			files: map[string]string{
				"_markup/render-link.html":                 "{{/* render-link links.\n\n. hooks.LinkContext\n*/}}{{ .Destination }}",
				"_default/_markup/render-image.html":       "{{/* render-image shows. */}}",
				"_markup/render-heading.html":              "\n{{/* render-heading heads.\n\n. hooks.LinkContext\n*/}}",
				"_markup/render-table.html":                "{{/* render-table x.\n\n. hooks.TableContext optional\n*/}}",
				"_markup/render-passthrough-inline.html":   "{{/* render-passthrough-inline x.\n\n. hooks.PassthroughContext\nreturns string\n*/}}{{ return 1 }}",
				"_markup/render-blockquote-alert.html":     "{{/* render-blockquote-alert x.\n\nx int\n*/}}{{ .x }}",
				"blog/_markup/render-codeblock-go.rss.xml": "{{/* render-codeblock-go x.\n\n. hooks.CodeblockContext\n*/}}\n{{ return 1 }}",
				"_markup/render-foo.html":                  "{{/* render-foo x.\n\n. int\n*/}}{{ return 1 }}",
			},
			want: []string{
				`_default/_markup/render-image.html:1: [contract] render-image takes only the dot Hugo gives it: its contract declares . hooks.ImageLinkContext and nothing else`,
				`_markup/render-blockquote-alert.html:1: [contract] render-blockquote-alert takes only the dot Hugo gives it: its contract declares . hooks.BlockquoteContext and nothing else`,
				`_markup/render-heading.html:2: [contract] render-heading takes only the dot Hugo gives it: its contract declares . hooks.HeadingContext and nothing else`,
				`_markup/render-passthrough-inline.html:1: [contract] render-passthrough-inline takes only the dot Hugo gives it: its contract declares . hooks.PassthroughContext and nothing else`,
				`_markup/render-table.html:1: [contract] render-table takes only the dot Hugo gives it: its contract declares . hooks.TableContext and nothing else`,
				`blog/_markup/render-codeblock-go.rss.xml:5: [contract] the render hook returns a value, which its contract does not declare`,
			},
		},
		{
			name: "calls against contracts",
			files: map[string]string{
				"_partials/card.html":  "{{/*\ncard x.\n\npage page.Page\nsize int optional\n*/}}{{ .page }}{{ .size }}",
				"_partials/one.html":   "{{/* one x.\n\n. page.Page\n*/}}",
				"_partials/maybe.html": "{{/* maybe x.\n\n. page.Page optional\n*/}}",
				"_partials/over.html":  "over",
				"_partials/none.html":  "{{/* none takes nothing. */}}",
				"home.html": "{{ $k := \"page\" }}\n" +
					"{{ partial \"card\" (dict \"page\" . \"sise\" 3) }}\n" +
					"{{ partial \"card\" (dict \"size\" 3) }}\n" +
					"{{ partial \"card\" }}{{ partial \"card\" nil }}\n" +
					"{{ partial \"card\" \"x\" }}{{ partial \"card\" 3 }}{{ partial \"card\" true }}\n" +
					"{{ partial \"one\" }}{{ partial \"maybe\" }}{{ partial \"one\" nil }}\n" +
					"{{ partial \"card\" (dict $k 1 \"bad\" 2) }}\n" +
					"{{ partialCached \"card\" (dict \"nope\" 1) \"v\" }}\n" +
					"{{ partial \"ext\" (dict \"page\" 1) }}{{ partial \"over\" (dict) }}{{ partial \"broken\" (dict \"x\" 1) }}\n" +
					"{{ partial \"one\" \"x\" }}{{ \"v\" | partialCached \"card\" (dict) }}{{ partial \"none\" (dict \"x\" 1) }}",
			},
			imports: []map[string]string{{
				"_partials/ext.html":    "{{/* ext x.\n\nother string\n*/}}",
				"_partials/over.html":   "{{/* over x.\n\npage page.Page\n*/}}",
				"_partials/broken.html": "{{/* broken x.\n\nnot a declaration\n*/}}",
			}},
			want: []string{
				`home.html:2: [params] partial "card" has no parameter "sise"`,
				`home.html:3: [params] partial "card" needs parameter "page", page.Page`,
				`home.html:4: [params] partial "card" needs parameter "page", page.Page`,
				`home.html:4: [params] partial "card" needs parameter "page", page.Page`,
				`home.html:5: [params] partial "card" takes its parameters by name, in a dict`,
				`home.html:5: [params] partial "card" takes its parameters by name, in a dict`,
				`home.html:5: [params] partial "card" takes its parameters by name, in a dict`,
				`home.html:6: [params] partial "one" takes page.Page as dot, and is given nothing`,
				`home.html:6: [params] partial "one" takes page.Page as dot, and is given nothing`,
				`home.html:7: [params] partial "card" has no parameter "bad"`,
				`home.html:8: [params] partial "card" has no parameter "nope"`,
				`home.html:8: [params] partial "card" needs parameter "page", page.Page`,
				`home.html:9: [params] partial "ext" has no parameter "page"`,
				`home.html:9: [params] partial "ext" needs parameter "other", string`,
				`home.html:10: [params] partial "card" needs parameter "page", page.Page`,
				`home.html:10: [params] partial "none" has no parameter "x"`,
			},
		},
		{
			name: "shortcode contracts Vet cannot read",
			files: map[string]string{
				"shortcodes/dot.html":      "{{/* dot x.\n\n. string\nreturns string */}}",
				"shortcodes/inner.html":    "{{/* inner x.\n\n0 inner template.HTML\n0 a string\n0 b string */}}",
				"shortcodes/types.html":    "{{/* types x.\n\np page.Page\na.b string\n-1 c string\nd string required\n01 e string\n+1 f string\n1 int */}}",
				"shortcodes/gap.html":      "{{/* gap x.\n\n0 a string\n2 b string */}}",
				"shortcodes/order.html":    "{{/* order x.\n\n0 a string optional\n1 b int\n2 c bool optional */}}",
				"_partials/positions.html": "{{/* positions x.\n\n0 a string */}}",
			},
			want: []string{
				`_partials/positions.html:3: [contract] only a shortcode takes a parameter by position`,
				`shortcodes/dot.html:3: [contract] a shortcode takes parameters and what is between its tags, and returns nothing: its contract declares no .`,
				`shortcodes/dot.html:4: [contract] a shortcode takes parameters and what is between its tags, and returns nothing: its contract declares no returns`,
				`shortcodes/gap.html:3: [contract] the contract declares no position 1, but a later one: positions count from 0 without a gap`,
				`shortcodes/inner.html:3: [contract] inner is what is between the shortcode's tags, which it takes by no position`,
				`shortcodes/inner.html:5: [contract] the contract declares position 0 twice`,
				`shortcodes/order.html:4: [contract] b comes by position after an optional parameter, so it must be optional too`,
				`shortcodes/types.html:3: [contract] a shortcode is given strings, numbers and bools: p is page.Page, not string, bool, int, float64 or any`,
				`shortcodes/types.html:4: [contract] "a.b" is no name a shortcode call can give a parameter: it starts with a letter or _ and holds letters, digits, _ and -`,
				`shortcodes/types.html:5: [contract] "-1 c string" declares neither "name type", "N name type" nor "inner type", each optionally followed by "optional"`,
				`shortcodes/types.html:6: [contract] "d string required" declares neither "name type", "N name type" nor "inner type", each optionally followed by "optional"`,
				`shortcodes/types.html:7: [contract] "01 e string" declares neither "name type", "N name type" nor "inner type", each optionally followed by "optional"`,
				`shortcodes/types.html:8: [contract] "+1 f string" declares neither "name type", "N name type" nor "inner type", each optionally followed by "optional"`,
				`shortcodes/types.html:9: [contract] "1" is no name a shortcode call can give a parameter: it starts with a letter or _ and holds letters, digits, _ and -`,
			},
		},
		{
			name: "shortcode bodies",
			files: map[string]string{
				"shortcodes/both.html": "{{/* both x.\n\n0 id string\n1 size int optional\ntheme string optional\ninner template.HTML\n*/}}" +
					"{{ .Get 0 }}{{ .Get \"id\" }}{{ with .Get 1 }}{{ $.Get \"size\" }}{{ .Get \"no\" }}{{ end }}" +
					"{{ .Params.theme }}{{ .Inner }}",
				"shortcodes/one-way.html": "{{/* one-way x.\n\n0 id string\n1 size int optional\n2 theme string optional\ninner template.HTML */}}" +
					"{{ .Get 0 }}{{ .Get \"size\" }}{{ index .Params 2 }}\n{{ .Get 3 }}{{ .Get \"nope\" }}{{ .Params.other }}{{ isset .Params \"zap\" }}",
				"shortcodes/inner.html":  "{{/* inner x. */}}\n{{ .InnerDeindent }}",
				"shortcodes/unread.html": "{{/* unread x.\n\ninner template.HTML optional */}}",
				"shortcodes/key.html":    "{{/* key x.\n\n0 id string */}}{{ $k := \"id\" }}{{ .Get $k }}",
				"shortcodes/params.html": "{{/* params x.\n\n0 id string */}}{{ range $k, $v := .Params }}{{ end }}",
				"shortcodes/float.html":  "{{/* float x.\n\n0 id string */}}{{ .Get 1.5 }}",
				"shortcodes/piped.html":  "{{/* piped x.\n\n0 id string */}}{{ \"id\" | .Get }}",
				"shortcodes/tmpl.html":   "{{/* tmpl x.\n\n0 id string */}}{{ template \"x\" (.Get 0) }}{{ .Get \"id\" }}",
				"shortcodes/chain.html":  "{{/* chain x.\n\n0 id string */}}{{ (.Get 0).X }}{{ .Get \"id\" }}",
				"shortcodes/paren.html":  "{{/* paren x.\n\n0 id string */}}{{ printf \"%v\" (default 1 (.Get 0)) }}{{ .Get \"id\" }}",
				"shortcodes/iffy.html":   "{{/* iffy x.\n\n0 id string\n1 x string optional */}}{{ if true }}{{ .Get \"id\" }}{{ isset .Params \"x\" }}{{ else }}{{ .Get 0 }}{{ end }}{{ .Get 1 }}",
				"shortcodes/named.html":  "{{/* named x.\n\ncolor string optional */}}{{ .Get \"color\" }}",
				"shortcodes/none.html":   "{{ .Get 9 }}{{ .Inner }}",
				"shortcodes/broken.html": "{{/* broken x.\n\n. string */}}{{ .Get 9 }}",
				"shortcodes/ranged.html": "{{/* ranged x.\n\n0 id string */}}{{ range .Get 0 }}{{ .Get \"nope\" }}{{ else }}{{ .Get \"id\" }}{{ end }}",
				"shortcodes/parent.html": "{{/* parent x. */}}{{ .Parent.Get 0 }}{{ .Page.Params.x }}{{ .Get }}{{ template \"y\" }}",
			},
			want: []string{
				`shortcodes/broken.html:3: [contract] a shortcode takes parameters and what is between its tags, and returns nothing: its contract declares no .`,
				`shortcodes/inner.html:2: [contract] the shortcode reads what is between its tags, which its contract does not declare: declare inner template.HTML`,
				`shortcodes/one-way.html:3: [contract] the contract lets id come by name, but the shortcode never reads .Get "id"`,
				`shortcodes/one-way.html:4: [contract] the contract lets size come by position 1, but the shortcode never reads .Get 1`,
				`shortcodes/one-way.html:5: [contract] the contract lets theme come by name, but the shortcode never reads .Get "theme"`,
				`shortcodes/one-way.html:6: [contract] the contract declares inner template.HTML, but the shortcode never reads .Inner`,
				`shortcodes/one-way.html:7: [contract] the shortcode reads "nope", which its contract does not declare`,
				`shortcodes/one-way.html:7: [contract] the shortcode reads "other", which its contract does not declare`,
				`shortcodes/one-way.html:7: [contract] the shortcode reads "zap", which its contract does not declare`,
				`shortcodes/one-way.html:7: [contract] the shortcode reads position 3, which its contract does not declare`,
				`shortcodes/unread.html:3: [contract] the contract declares inner template.HTML, but the shortcode never reads .Inner`,
			},
		},
		{
			name: "shortcode calls in content",
			files: map[string]string{
				"shortcodes/spotify/track.html": "{{/* spotify/track x.\n\n0 id string\n1 size string optional\ntheme string optional */}}" +
					"{{ .Get 0 }}{{ .Get \"id\" }}{{ .Get 1 }}{{ .Get \"size\" }}{{ .Get \"theme\" }}",
				"shortcodes/note.html": "{{/* note x.\n\n0 kind string optional\ninner template.HTML */}}{{ .Get 0 }}{{ .Get \"kind\" }}{{ .Inner }}",
				"shortcodes/wrap.html": "{{/* wrap x.\n\ninner template.HTML optional */}}{{ .Inner }}",
				"shortcodes/kinds.html": "{{/* kinds x.\n\n0 f float64 optional\n1 b bool optional\n2 n int optional\n3 a any optional */}}" +
					"{{ .Get 0 }}{{ .Get 1 }}{{ .Get 2 }}{{ .Get 3 }}{{ .Get \"f\" }}{{ .Get \"b\" }}{{ .Get \"n\" }}{{ .Get \"a\" }}",
				"shortcodes/named.html": "{{/* named x.\n\n0 a string\nb int */}}{{ .Get 0 }}{{ .Get \"a\" }}{{ .Get \"b\" }}",
				"shortcodes/plain.html": "{{ .Get 0 }}",
				"shortcodes/bad.html":   "{{/* bad x.\n\n. string */}}",
			},
			imports: []map[string]string{{
				"shortcodes/ext.html":  "{{/* ext x.\n\nid string */}}{{ .Get \"id\" }}",
				"shortcodes/note.html": "{{/* note x. */}}",
			}},
			content: map[string]string{
				"_index.md": "---\ntitle: \"{{< spotify/track 1 >}}\"\n---\n" +
					"{{< spotify/track \"abc\" >}} {{< spotify/track id=\"abc\" theme=`dark` >}} {{< Spotify/Track abc 2 >}}\n" +
					"{{< spotify/track 123 >}}\n" +
					"{{< spotify/track \"a\" \"b\" \"c\" >}}\n" +
					"{{< spotify/track idd=\"a\" >}}\n" +
					"{{< spotify/track >}}\n" +
					"{{< spotify/track a >}}x{{< /spotify/track >}}\n" +
					"{{< spotify/track a />}}\n" +
					"{{</* spotify/track 123 */>}} {{%/* spotify/track */%}} {{ .Get 0 }}\n" +
					"{{% note %}}text{{% /note %}} {{< note warning >}}{{< note />}}{{< /note >}}\n" +
					"{{< note >}}\n" +
					"{{< wrap />}} {{< wrap >}}{{< wrap >}}x{{< /wrap >}}{{< /wrap >}}\n" +
					"{{< kinds 3 true -2 x >}} {{< kinds 2.5 >}} {{< kinds f=+.5 b=false n=7 a=`y` >}} {{< kinds a=false >}}{{< kinds a=1 >}}{{< kinds a=1.5 >}}\n" +
					"{{< kinds \"x\" yes 2.5 >}}\n" +
					"{{< named \"a\" >}} {{< named a=\"a\" b=1 >}} {{< named \"a\" \"b\" >}}\n" +
					"{{< ext id=\"a\" >}} {{< ext \"a\" >}}\n" +
					"{{< plain 1 2 3 >}} {{< bad x >}} {{< unknown y >}} {{< spotify/track.inline 1 >}}{{< /spotify/track.inline >}}\n",
				"page.html":       "+++\ntitle = \"{{< spotify/track 1 >}}\"\n+++\n{{< spotify/track 1 >}}",
				"page.json.md":    "{\"title\": \"{{< spotify/track 1 >}} } \\\" {\", \"x\": {}}\n{{< spotify/track 1 >}}",
				"page.org":        "#+TITLE: {{< spotify/track 1 >}}\n#+AUTHOR: x\n{{< spotify/track 1 >}}",
				"data.json":       "x {{< spotify/track 1 >}}",
				".hidden.md":      "x {{< spotify/track 1 >}}",
				".drafts/page.md": "x {{< spotify/track 1 >}}",
				"unreadable.md":   "x {{< spotify/track 1 >}}\n{{< spotify/track \"a >}}\n{{< spotify/track 1 >}}",
				"blog/post.MD":    "x\n{{< spotify/track 1 >}}",
			},
			want: []string{
				`shortcodes/bad.html:3: [contract] a shortcode takes parameters and what is between its tags, and returns nothing: its contract declares no .`,
				`content/_index.md:4: [params] shortcode "Spotify/Track" takes parameter "size" as string, and is given the int 2: quote it`,
				`content/_index.md:5: [params] shortcode "spotify/track" takes parameter "id" as string, and is given the int 123: quote it`,
				`content/_index.md:6: [params] shortcode "spotify/track" takes 2 parameters by position, not 3`,
				`content/_index.md:7: [params] shortcode "spotify/track" has no parameter "idd"`,
				`content/_index.md:7: [params] shortcode "spotify/track" needs parameter "id", string`,
				`content/_index.md:8: [params] shortcode "spotify/track" needs parameter "id", string`,
				`content/_index.md:9: [params] shortcode "spotify/track" takes nothing between its tags, and is closed`,
				`content/_index.md:10: [params] shortcode "spotify/track" takes nothing between its tags, and is self-closed`,
				`content/_index.md:12: [params] shortcode "note" needs template.HTML between its tags, and is self-closed`,
				`content/_index.md:13: [params] shortcode "note" takes template.HTML between its tags, and is neither closed nor self-closed`,
				`content/_index.md:16: [params] shortcode "kinds" takes parameter "b" as bool, and is given the string "yes"`,
				`content/_index.md:16: [params] shortcode "kinds" takes parameter "f" as float64, and is given the string "x"`,
				`content/_index.md:16: [params] shortcode "kinds" takes parameter "n" as int, and is given the float64 2.5`,
				`content/_index.md:17: [params] shortcode "named" needs parameter "b", int, which it takes only by name: give its parameters by name`,
				`content/_index.md:17: [params] shortcode "named" needs parameter "b", int, which it takes only by name: give its parameters by name`,
				`content/_index.md:17: [params] shortcode "named" takes 1 parameter by position, not 2`,
				`content/_index.md:18: [params] shortcode "ext" needs parameter "id", string, which it takes only by name: give its parameters by name`,
				`content/_index.md:18: [params] shortcode "ext" takes 0 parameters by position, not 1`,
				`content/blog/post.MD:2: [params] shortcode "spotify/track" takes parameter "id" as string, and is given the int 1: quote it`,
				`content/page.html:4: [params] shortcode "spotify/track" takes parameter "id" as string, and is given the int 1: quote it`,
				`content/page.json.md:2: [params] shortcode "spotify/track" takes parameter "id" as string, and is given the int 1: quote it`,
				`content/page.org:3: [params] shortcode "spotify/track" takes parameter "id" as string, and is given the int 1: quote it`,
				`content/unreadable.md:1: [params] shortcode "spotify/track" takes parameter "id" as string, and is given the int 1: quote it`,
				`content/unreadable.md:2: [shortcode] Hugo cannot read this shortcode tag: spotify/track is given a value whose " is never closed`,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var imports []Module
			for _, files := range tc.imports {
				imports = append(imports, Module{Path: "example.com/imported", Layouts: layouts(files)})
			}

			mod := Module{Path: "example.com/mod", Layouts: layouts(tc.files)}
			if tc.content != nil {
				mod.Content = layouts(tc.content)
			}

			problems, err := Vet(mod, imports...)
			if err != nil {
				t.Fatal(err)
			}

			var got []string
			for _, p := range problems {
				file, rest, _ := strings.Cut(p.String(), ": ")
				if p.Content {
					file = "content/" + file
				}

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

	for _, bad := range []string{"c.md", "."} {
		if _, err := Vet(Module{Path: "example.com/unreadable", Layouts: layouts(nil), Content: brokenFS{layouts(map[string]string{"c.md": "c"}), bad}}); err == nil {
			t.Errorf("Vet() read content %s, which cannot be read", bad)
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

// TestVetAnyOtherParameter: a shortcode whose contract declares "..." takes a parameter by any name, of that type.
func TestVetAnyOtherParameter(t *testing.T) {
	t.Parallel()

	mod := Module{
		Path: "example.com/mod",
		Layouts: layouts(map[string]string{
			"shortcodes/div.html":   "{{/* div x.\n\nid string optional\n... string\ninner template.HTML */}}{{ .Get \"id\" }}{{ range $k, $v := .Params }}{{ end }}{{ .Inner }}",
			"shortcodes/num.html":   "{{/* num x.\n\n... int */}}{{ range .Params }}{{ end }}",
			"shortcodes/bad.html":   "{{/* bad x.\n\n0 ... string */}}",
			"shortcodes/chan.html":  "{{/* chan x.\n\n... chan */}}",
			"shortcodes/list.html":  "{{/* list x.\n\n... []string */}}",
			"shortcodes/worse.html": "{{/* worse x.\n\n... string optional */}}",
			"partials/p.html":       "{{/* p x.\n\n... string */}}",
		}),
		Content: layouts(map[string]string{
			"_index.md": "x\n{{< div class=\"a\" data-x=`b` >}}x{{< /div >}} {{< div id=\"i\" >}}x{{< /div >}}\n" +
				"{{< div class=3 >}}x{{< /div >}}\n" +
				"{{< num a=1 b=2 >}} {{< num >}}\n" +
				"{{< num a=\"one\" >}}\n" +
				"{{< num 1 >}}\n",
		}),
	}

	problems, err := Vet(mod)
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, p := range problems {
		got = append(got, p.String())
	}

	want := []string{
		`partials/p.html:3: only a shortcode takes parameters by any other name`,
		`shortcodes/bad.html:3: ... is any other parameter by name: it has no position, and none is needed`,
		`shortcodes/chan.html:3: the contract gives ... the type "chan", which is not a type`,
		`shortcodes/list.html:3: a shortcode is given strings, numbers and bools: ... is []string, not string, bool, int, float64 or any`,
		`shortcodes/worse.html:3: ... is any other parameter by name: it has no position, and none is needed`,
		`_index.md:3: shortcode "div" takes parameter "class" as string, and is given the int 3: quote it`,
		`_index.md:5: shortcode "num" takes parameter "a" as int, and is given the string "one"`,
		`_index.md:6: shortcode "num" takes 0 parameters by position, not 1`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestDocAnyOtherParameter: the reference says a shortcode takes any other parameter.
func TestDocAnyOtherParameter(t *testing.T) {
	t.Parallel()

	ref, err := Doc(Module{Path: "example.com/mod", Layouts: layouts(map[string]string{
		"shortcodes/div.html": "{{/* div x.\n\n... string */}}{{ range .Params }}{{ end }}",
	})})
	if err != nil {
		t.Fatal(err)
	}

	md := string(ref.Markdown("docs"))
	if !strings.Contains(md, "Takes any other parameter by name, as `string`.") || strings.Contains(md, "Takes nothing.") {
		t.Errorf("reference:\n%s", md)
	}
}
