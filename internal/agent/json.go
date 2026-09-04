package agent

import (
	"errors"
	"strings"
)

var errNoJSON = errors.New("no JSON object found in model reply")

// ExtractJSON pulls the outermost JSON object out of a model reply.
//
// Models wrap their answer in prose, in a ```json fence, or in both, and json.Unmarshal then fails
// on the first byte. Brace counting is used rather than a fence strip, because a reply that opens
// with prose and never fences is just as common.
func ExtractJSON(s string) (string, error) {
	start := strings.IndexByte(s, '{')
	if start < 0 {
		return "", errNoJSON
	}
	depth, inStr, esc := 0, false, false
	for i := start; i < len(s); i++ {
		c := s[i]
		switch {
		case esc:
			esc = false
		case inStr && c == '\\':
			esc = true
		case c == '"':
			inStr = !inStr
		case inStr:
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				return s[start : i+1], nil
			}
		}
	}
	return "", errNoJSON
}
