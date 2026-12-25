package tmplkit

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeEnv names the fake gotmplfmt the test binary runs as when it runs as
// gotmplfmt.
const fakeEnv = "TMPLKIT_FAKE_GOTMPLFMT"

// fakes are what each fake gotmplfmt does to the template it reads.
var fakes = map[string]func(string) string{
	"same":  func(s string) string { return s },
	"split": split,
	"wrap": func(s string) string {
		return strings.NewReplacer(">{{", ">\n{{", "}}<", "}}\n<").Replace(s)
	},
	"indent": func(s string) string { return strings.ReplaceAll(s, "\n  ", "\n\t") },
	"indent-break": func(s string) string {
		return strings.NewReplacer("\n  ", "\n\t", "<a></a>", "<a>\n</a>").Replace(s)
	},
	"lstrip":      func(s string) string { return strings.ReplaceAll(s, "}}  ", "}}") },
	"break-tags":  func(s string) string { return strings.ReplaceAll(s, "></", ">\n</") },
	"lead":        func(s string) string { return "\n" + s },
	"trail":       func(s string) string { return s + "\n" },
	"untrim":      func(s string) string { return split(strings.ReplaceAll(s, "{{-", "{{")) },
	"rename":      func(s string) string { return strings.ReplaceAll(s, ".x", ".y") },
	"garble":      func(string) string { return "{{ if }}" },
	"undefine":    func(s string) string { return strings.ReplaceAll(s, `{{ define "a" }}x{{ end }}`, "") },
	"define":      func(s string) string { return s + `{{ define "b" }}{{ end }}` },
	"join":        func(s string) string { return strings.ReplaceAll(s, "}} {{", "}}{{") },
	"wrap-if":     func(s string) string { return strings.ReplaceAll(s, "{{ .x }}", "{{ if .x }}{{ end }}") },
	"append":      func(s string) string { return s + "{{ .z }}" },
	"cut":         func(s string) string { return strings.ReplaceAll(s, "{{ .y }}", "") },
	"unpre":       func(s string) string { return strings.ReplaceAll(s, "pre>", "div>") },
	"unclose":     func(s string) string { return strings.ReplaceAll(s, "</pre>b", "") },
	"pre-newline": func(s string) string { return strings.ReplaceAll(s, "<pre>", "<pre>\n") },
	"rstrip":      func(s string) string { return strings.ReplaceAll(s, " {{", "{{") },
	"eol": func(s string) string {
		if !strings.HasSuffix(s, "\n") {
			s += "\n"
		}

		return s
	},
	"around-a": func(s string) string { return strings.ReplaceAll(s, "}}a", "}}\na\n") },
	"comment-lines": func(s string) string {
		return strings.NewReplacer("{{/*", "\n{{/*", "*/}}", "*/}}\n").Replace(s)
	},
}

// split puts a newline between every two actions, as gotmplfmt does where it
// gives each its own line.
func split(s string) string { return strings.ReplaceAll(s, "}}{{", "}}\n{{") }

func TestMain(m *testing.M) {
	if name, ok := os.LookupEnv(fakeEnv); ok {
		os.Exit(fake(name))
	}

	os.Exit(runTests(m))
}

// fake runs as the fake gotmplfmt named name.
func fake(name string) int {
	if name == "fail" {
		fmt.Fprintln(os.Stderr, "boom")

		return 1
	}

	f, ok := fakes[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "no fake gotmplfmt %q\n", name)

		return 2
	}

	src, err := io.ReadAll(os.Stdin)
	if err == nil {
		_, err = io.WriteString(os.Stdout, f(string(src)))
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 2
	}

	return 0
}

// runTests puts a copy of the test binary first on PATH as gotmplfmt, acting as
// the fake that leaves templates as they are unless a test names another,
// and runs the tests.
func runTests(m *testing.M) int {
	dir, err := os.MkdirTemp("", "tmplkit")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	code := 1
	if err := installFake(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
	} else {
		code = m.Run()
	}

	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	return code
}

func installFake(dir string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	data, err := os.ReadFile(exe)
	if err != nil {
		return err
	}

	name := "gotmplfmt"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	if err := os.WriteFile(filepath.Join(dir, name), data, 0o755); err != nil {
		return err
	}

	if err := os.Setenv(fakeEnv, "same"); err != nil {
		return err
	}

	return os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}
