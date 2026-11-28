package tests

import (
	"testing"
	"testing/fstest"

	"github.com/Leoj030/go-luau/luau"
)

// runFallback serves files through FSRequirer with opts and runs one script.
func runFallback(t *testing.T, files map[string]string, script string, opts ...luau.FSOption) ([]any, error) {
	t.Helper()
	fsys := fstest.MapFS{}
	for name, src := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(src)}
	}
	L := newState(t)
	if err := L.OpenRequire(luau.FSRequirer(fsys, opts...)); err != nil {
		t.Fatal(err)
	}
	bc, err := luau.Compile(files[script])
	if err != nil {
		t.Fatalf("compile %s: %v", script, err)
	}
	if err := L.Load(bc, "@"+script); err != nil {
		t.Fatalf("load %s: %v", script, err)
	}
	return L.Call()
}

func wantFallbackString(t *testing.T, res []any, err error, want string) {
	t.Helper()
	if err != nil || len(res) != 1 || res[0] != want {
		t.Errorf("got %v, %v; want [%s]", res, err, want)
	}
}

func TestFallbackResolvesAlias(t *testing.T) {
	files := map[string]string{
		"main.luau":      `return require("@lib/util")`,
		"lib/util.luau":  `return "from fallback"`,
		".ceilo/.luaurc": `{"aliases": {"lib": "../lib"}}`,
	}
	res, err := runFallback(t, files, "main.luau", luau.WithConfigFallback(".ceilo"))
	wantFallbackString(t, res, err, "from fallback")
}

func TestFallbackIsOffByDefault(t *testing.T) {
	files := map[string]string{
		"main.luau":      `return require("@lib/util")`,
		"lib/util.luau":  `return "from fallback"`,
		".ceilo/.luaurc": `{"aliases": {"lib": "../lib"}}`,
	}
	if _, err := runFallback(t, files, "main.luau"); err == nil {
		t.Error("an alias in an unregistered config must not resolve")
	}
}

func TestFallbackOnlyChecksRegisteredDirs(t *testing.T) {
	files := map[string]string{
		"main.luau":      `return require("@lib/util")`,
		"lib/util.luau":  `return "x"`,
		".other/.luaurc": `{"aliases": {"lib": "../lib"}}`,
	}
	if _, err := runFallback(t, files, "main.luau", luau.WithConfigFallback(".ceilo")); err == nil {
		t.Error("only the registered directory may be consulted")
	}
}

func TestFallbackMainConfigWins(t *testing.T) {
	files := map[string]string{
		"main.luau":       `return require("@lib/util")`,
		".luaurc":         `{"aliases": {"lib": "./real"}}`,
		"real/util.luau":  `return "main"`,
		".ceilo/.luaurc":  `{"aliases": {"lib": "../other"}}`,
		"other/util.luau": `return "fallback"`,
	}
	res, err := runFallback(t, files, "main.luau", luau.WithConfigFallback(".ceilo"))
	wantFallbackString(t, res, err, "main")
}

func TestFallbackOrder(t *testing.T) {
	files := map[string]string{
		"main.luau":        `return require("@lib/util")`,
		".a/.luaurc":       `{"aliases": {"lib": "../first"}}`,
		".b/.luaurc":       `{"aliases": {"lib": "../second"}}`,
		".c/.luaurc":       `{"aliases": {"unrelated": "../x"}}`,
		"first/util.luau":  `return "first"`,
		"second/util.luau": `return "second"`,
	}
	res, err := runFallback(t, files, "main.luau", luau.WithConfigFallback(".a", ".b"))
	wantFallbackString(t, res, err, "first")

	res, err = runFallback(t, files, "main.luau", luau.WithConfigFallback(".b", ".a"))
	wantFallbackString(t, res, err, "second")

	// A directory that doesn't define the alias is skipped.
	res, err = runFallback(t, files, "main.luau", luau.WithConfigFallback(".c", ".b"))
	wantFallbackString(t, res, err, "second")
}

func TestFallbackLuaurcSyntax(t *testing.T) {
	files := map[string]string{
		"lower.luau":    `return require("@lib/util")`,
		"upper.luau":    `return require("@LIB/util")`,
		"lib/util.luau": `return "ok"`,
		".ceilo/.luaurc": `{
	// aliases used by the editor
	"aliases": {
		/* the library */
		"Lib": "../lib",
	},
}`,
	}
	for _, script := range []string{"lower.luau", "upper.luau"} {
		res, err := runFallback(t, files, script, luau.WithConfigFallback(".ceilo"))
		wantFallbackString(t, res, err, "ok")
	}
}

func TestFallbackFromNestedScript(t *testing.T) {
	files := map[string]string{
		"main.luau":       `return require("./src/deep/x")`,
		"src/deep/x.luau": `return require("@lib/util")`,
		"lib/util.luau":   `return "nested"`,
		".ceilo/.luaurc":  `{"aliases": {"lib": "../lib"}}`,
	}
	res, err := runFallback(t, files, "main.luau", luau.WithConfigFallback(".ceilo"))
	wantFallbackString(t, res, err, "nested")
}

func TestFallbackAliasToDirectoryWithInit(t *testing.T) {
	files := map[string]string{
		"main.luau":      `return require("@lib")`,
		"lib/init.luau":  `return "init"`,
		".ceilo/.luaurc": `{"aliases": {"lib": "../lib"}}`,
	}
	res, err := runFallback(t, files, "main.luau", luau.WithConfigFallback(".ceilo"))
	wantFallbackString(t, res, err, "init")
}

func TestFallbackBadTargets(t *testing.T) {
	cases := map[string]string{
		"missing target":        `{"aliases": {"lib": "../nope"}}`,
		"absolute path":         `{"aliases": {"lib": "/lib"}}`,
		"escapes the root":      `{"aliases": {"lib": "../../lib"}}`,
		"alias is not a string": `{"aliases": {"lib": 5}}`,
		"broken json":           `{"aliases": `,
	}
	for name, rc := range cases {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"main.luau":      `return require("@lib/util")`,
				"lib/util.luau":  `return "x"`,
				".ceilo/.luaurc": rc,
			}
			if _, err := runFallback(t, files, "main.luau", luau.WithConfigFallback(".ceilo")); err == nil {
				t.Error("expected require to fail")
			}
		})
	}
}
