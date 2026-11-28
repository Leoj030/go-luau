package luau

import (
	"reflect"
	"testing"
)

func TestParseLuaurcAliases(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    map[string]string
		wantErr bool
	}{
		{"plain", `{"aliases":{"lib":"./lib"}}`, map[string]string{"lib": "./lib"}, false},
		{"comments and trailing commas",
			"{\n// line\n\"aliases\": { /* block */ \"Lib\": \"../lib\", \"url\": \"a//b\",\n},\n}",
			map[string]string{"lib": "../lib", "url": "a//b"}, false},
		{"comma and brace inside a string", `{"aliases":{"a":"x,}"}}`, map[string]string{"a": "x,}"}, false},
		{"byte order mark", "\xef\xbb\xbf{\"aliases\":{\"a\":\"b\"}}", map[string]string{"a": "b"}, false},
		{"non-string values are ignored", `{"aliases":{"a":1,"b":"x"}}`, map[string]string{"b": "x"}, false},
		{"no aliases", `{"languageMode":"strict"}`, map[string]string{}, false},
		{"broken", `{"aliases":`, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseLuaurcAliases([]byte(tt.src))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestJoinAliasPath(t *testing.T) {
	tests := []struct {
		dir, value string
		want       string
		ok         bool
	}{
		{".ceilo", "../lib", "lib", true},
		{".ceilo", "./src", ".ceilo/src", true},
		{".", "./lib", "lib", true},
		{".ceilo", "..", "", true},
		{".", "a\\b", "a/b", true},
		{".ceilo", "../..", "", false},
		{".", "/abs", "", false},
		{".", "C:/x", "", false},
		{".", "~/x", "", false},
		{".", "", "", false},
	}
	for _, tt := range tests {
		got, ok := joinAliasPath(tt.dir, tt.value)
		if got != tt.want || ok != tt.ok {
			t.Errorf("joinAliasPath(%q, %q) = %q, %v; want %q, %v", tt.dir, tt.value, got, ok, tt.want, tt.ok)
		}
	}
}
