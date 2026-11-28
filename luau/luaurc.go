package luau

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// parseLuaurcAliases reads the aliases of a .luaurc file. The keys of the
// result are lower case, because aliases don't care about case. An alias
// whose value isn't a string is ignored.
//
// .luaurc is JSON that also allows comments and trailing commas, which
// encoding/json rejects, so both are removed first.
func parseLuaurcAliases(data []byte) (map[string]string, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	data = stripTrailingCommas(stripJSONComments(data))

	var rc struct {
		Aliases map[string]any `json:"aliases"`
	}
	if err := json.Unmarshal(data, &rc); err != nil {
		return nil, err
	}

	keys := make([]string, 0, len(rc.Aliases))
	for k := range rc.Aliases {
		keys = append(keys, k)
	}
	sort.Strings(keys) // so two keys that differ only in case always pick the same winner

	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if s, ok := rc.Aliases[k].(string); ok {
			out[strings.ToLower(k)] = s
		}
	}
	return out, nil
}

// stripJSONComments removes // and /* */ comments that are outside strings.
func stripJSONComments(src []byte) []byte {
	out := make([]byte, 0, len(src))
	inString := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inString {
			out = append(out, c)
			if c == '\\' && i+1 < len(src) {
				i++
				out = append(out, src[i])
			} else if c == '"' {
				inString = false
			}
			continue
		}
		switch {
		case c == '"':
			inString = true
			out = append(out, c)
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
			out = append(out, '\n')
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			i += 2
			for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i++ // onto the closing '/'; the loop moves past it
			out = append(out, ' ')
		default:
			out = append(out, c)
		}
	}
	return out
}

// stripTrailingCommas removes a comma that is followed only by white space
// and then a closing } or ], when it is outside a string.
func stripTrailingCommas(src []byte) []byte {
	out := make([]byte, 0, len(src))
	inString := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inString {
			out = append(out, c)
			if c == '\\' && i+1 < len(src) {
				i++
				out = append(out, src[i])
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
		}
		if c == ',' {
			j := i + 1
			for j < len(src) && (src[j] == ' ' || src[j] == '\t' || src[j] == '\n' || src[j] == '\r') {
				j++
			}
			if j < len(src) && (src[j] == '}' || src[j] == ']') {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

// joinAliasPath turns an alias value found in dir/.luaurc into a path in the
// file system, relative to dir, the way Luau does for its own configuration
// files. It reports false for values that can't be reached: absolute paths,
// home paths, empty values, and paths that climb out of the root.
func joinAliasPath(dir, value string) (string, bool) {
	value = strings.ReplaceAll(value, "\\", "/")
	if value == "" || strings.HasPrefix(value, "/") || strings.HasPrefix(value, "~") ||
		(len(value) >= 2 && value[1] == ':') {
		return "", false
	}
	p := path.Join(dir, value)
	if p == "." {
		return "", true // the root
	}
	if !fs.ValidPath(p) {
		return "", false
	}
	return p, true
}
