package tmplkit

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// render is a tag as name@line, with / for a closing tag, its arguments, and closed, self or inline.
func render(t *tag) string {
	var b strings.Builder

	if t.closing {
		b.WriteString("/")
	}

	fmt.Fprintf(&b, "%s@%d", t.name, t.line)

	for _, a := range t.args {
		b.WriteString(" ")

		if a.name != "" {
			b.WriteString(a.name + "=")
		}

		fmt.Fprintf(&b, "%#v", a.value)
	}

	for _, f := range []struct {
		on   bool
		flag string
	}{{t.closed, " closed"}, {t.selfClosing, " self"}, {t.inline, " inline"}} {
		if f.on {
			b.WriteString(f.flag)
		}
	}

	return b.String()
}

func TestShortcodeTags(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		src  string
		want []string
		err  string
	}{
		{src: ""},
		{src: "text {{ .x }} {{ <a> }} {{< a >}}", want: []string{"a@1"}},
		{
			src:  "{{< a 1 -2 1.5 -.5 1.2.3 true false x_y-z \"q\" `r` \\\"e f\\\" \"\\\"\" >}}",
			want: []string{`a@1 1 -2 1.5 -0.5 "1.2.3" true false "x_y-z" "q" "r" "e f" "\""`},
		},
		{
			src:  "{{< a b=1 c=\"x\" d=`y\nz` e=\\\"z w\\\" f=true g=-1.5 h=+3 i=x:y j = 2 >}}",
			want: []string{"a@1 b=1 c=\"x\" d=\"y\\nz\" e=\"z w\" f=true g=-1.5 h=3 i=\"x:y\" j=2"},
		},
		{src: "{{% a %}}x{{% /a %}}", want: []string{"a@1 closed"}},
		{
			src:  "{{< a >}}{{< b >}}\n{{< a >}}{{< /a >}}{{< / a >}}",
			want: []string{"a@1 closed", "b@1", "a@2 closed"},
		},
		{src: "{{< a />}} {{< a / >}} {{< a 1 />}}", want: []string{"a@1 self", "a@1 self", "a@1 1 self"}},
		{src: "{{< a >}}\n{{< a >}}{{< /a >}}", want: []string{"a@1", "a@2 closed"}},
		{src: "{{</* a 1 */>}} {{%/* a */%}} {{</*a*/>}}"},
		{src: "{{< a.inline >}}x{{< /a.inline >}}", want: []string{"a.inline@1 closed inline"}},
		{src: "{{< a\n  b=1\n>}}\n{{< ä >}} {{< spotify/track-x >}}", want: []string{"a@1 b=1", "ä@4", "spotify/track-x@4"}},
		{src: "---\ntitle: \"{{< a >}}\"\n---\n{{< b >}}", want: []string{"b@4"}},
		{src: "{{< >}}", err: "1: the shortcode tag names no shortcode"},
		{src: "{{< / >}}", err: "1: the shortcode tag names no shortcode"},
		{src: "x\n{{<", err: "2: the shortcode tag is never closed with >}}"},
		{src: "{{% a", err: "1: the shortcode tag is never closed with %}}"},
		{src: "{{< \"a\" >}}", err: "1: the shortcode tag starts with '\"', where its name should be"},
		{src: "{{< a.b >}}", err: "1: only a shortcode defined inline has a . in its name, before inline"},
		{src: "{{< a >}}{{< /a b >}}", want: []string{"a@1"}, err: "1: the closing tag of a holds more than its name"},
		{src: "{{< a / b >}}", err: "1: the tag of a holds nothing after its / but >}}"},
		{src: "{{< a b=1 c >}}", err: "1: a is given c by position after a parameter by name: a call gives all its parameters by position or all by name"},
		{src: "{{< a b=1 \"c\" >}}", err: "1: a is given a parameter by position after one by name: a call gives all its parameters by position or all by name"},
		{src: "{{< a b c=1 >}}", err: "1: a is given c by name after a parameter by position: a call gives all its parameters by position or all by name"},
		{src: "{{< a \"b >}}", err: "1: a is given a value whose \" is never closed"},
		{src: "{{< a \"b\nc\" >}}", err: "1: a is given a value whose \" is never closed"},
		{src: "{{< a `b >}}", err: "1: a is given a value whose ` is never closed"},
		{src: "{{< a b=\\\"c\n\\\" >}}", err: "1: a is given a value whose \\\" is never closed"},
		{src: "{{< a +3 >}}", err: "1: a is given '+', which is neither a parameter nor quoted: quote a value that holds more than letters, digits, _, - and ."},
		{src: "{{< a b=1 :c >}}", err: "1: a is given ':', which is neither a parameter nor quoted: quote a value that holds more than letters, digits, _, - and ."},
		{src: "{{< a >}}\n{{</* a", want: []string{"a@1"}, err: "2: the escaped shortcode tag is never closed with */>}}"},
		{src: "{{</*/>}}", err: "1: the escaped shortcode tag is never closed with */>}}"},
		{src: "{{< /a >}}", err: "1: the closing tag of a closes no call"},
		{src: "{{< a />}}{{< /a >}}", want: []string{"a@1 self"}, err: "1: the closing tag of a closes no call"},
	} {
		// Hugo reads a page that starts with { as JSON front matter.
		src := tc.src
		if strings.HasPrefix(src, "{") {
			src = "x " + src
		}

		tags, err := shortcodeTags([]byte(src))

		got := make([]string, 0, len(tags))
		for _, tg := range tags {
			got = append(got, render(tg))
		}

		if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
			t.Errorf("%q: tags\n%s\nwant\n%s", tc.src, strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
		}

		var gotErr string
		if err != nil {
			e := func() *tagError {
				target := &tagError{}
				_ = errors.As(err, &target)
				return target
			}()
			gotErr = fmt.Sprintf("%d: %s", e.line, e)
		}

		if gotErr != tc.err {
			t.Errorf("%q: error %q, want %q", tc.src, gotErr, tc.err)
		}
	}
}

func TestFrontMatterEnd(t *testing.T) {
	t.Parallel()

	for src, want := range map[string]string{
		"":                                "",
		"body":                            "body",
		" \n---\na: 1\n---\nbody":         "\nbody",
		"---\na: ---\n---":                "",
		"---\na: 1\n":                     "",
		"+++\na = 1\n+++body":             "body",
		`{"a": "}{\"", "b": {"c": 1}}x`:   "x",
		`{"a": 1`:                         "",
		"#+TITLE: x\n#+AUTHOR: y\nbody":   "body",
		"#+TITLE: x":                      "",
		"# heading":                       "# heading",
		"-x":                              "-x",
		"\t+++\n+++\n{{< a >}}":           "\n{{< a >}}",
		"{{< a >}}, as Hugo reads it too": ", as Hugo reads it too",
	} {
		if got := src[frontMatterEnd([]byte(src)):]; got != want {
			t.Errorf("%q: content %q, want %q", src, got, want)
		}
	}
}
