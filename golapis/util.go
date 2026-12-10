package golapis

import (
	"strings"
)

const upperhex = "0123456789ABCDEF"

// escapeURI percent-encodes a string according to nginx-lua escape_uri behavior.
// escapeType 0: Full URI - escapes space, #, %, ?, and bytes 0x00-0x1F, 0x7F-0xFF
// escapeType 2: URI component - escapes everything except A-Z, a-z, 0-9, -, ., _, ~
func escapeURI(s string, escapeType int) string {
	var sb strings.Builder
	sb.Grow(len(s) * 3) // Worst case: every byte gets escaped

	for i := 0; i < len(s); i++ {
		c := s[i]
		if shouldEscape(c, escapeType) {
			sb.WriteByte('%')
			sb.WriteByte(upperhex[c>>4])
			sb.WriteByte(upperhex[c&0x0F])
		} else {
			sb.WriteByte(c)
		}
	}

	return sb.String()
}

// shouldEscape returns true if the byte should be percent-encoded for the given escape type.
func shouldEscape(c byte, escapeType int) bool {
	if escapeType == 0 {
		// Type 0: Full URI escaping
		// Escape: space, #, %, ?, 0x00-0x1F, 0x7F-0xFF
		if c == ' ' || c == '#' || c == '%' || c == '?' {
			return true
		}
		if c <= 0x1F || c >= 0x7F {
			return true
		}
		return false
	}

	// Type 2 (default): URI component escaping
	// Keep only: A-Z, a-z, 0-9, -, ., _, ~
	if c >= 'A' && c <= 'Z' {
		return false
	}
	if c >= 'a' && c <= 'z' {
		return false
	}
	if c >= '0' && c <= '9' {
		return false
	}
	if c == '-' || c == '.' || c == '_' || c == '~' {
		return false
	}
	return true
}

// unescapeURI decodes a percent-encoded string with nginx-lua compatible behavior.
// - Decodes valid %XX sequences
// - Decodes + as space
// - Leaves invalid sequences unchanged (e.g., %zz, trailing %)
func unescapeURI(s string) string {
	// Fast path: no escapes
	if !strings.ContainsAny(s, "%+") {
		return s
	}

	var sb strings.Builder
	sb.Grow(len(s))

	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '+':
			sb.WriteByte(' ')
		case '%':
			if i+2 < len(s) {
				if decoded, ok := unhex(s[i+1], s[i+2]); ok {
					sb.WriteByte(decoded)
					i += 2
					continue
				}
			}
			// Invalid sequence: keep the %
			sb.WriteByte('%')
		default:
			sb.WriteByte(s[i])
		}
	}

	return sb.String()
}

// unhex decodes two hex characters to a byte.
// Returns the decoded byte and true if both characters are valid hex digits.
func unhex(hi, lo byte) (byte, bool) {
	h, ok1 := hexValue(hi)
	l, ok2 := hexValue(lo)
	if !ok1 || !ok2 {
		return 0, false
	}
	return h<<4 | l, true
}

// hexValue returns the numeric value of a hex character and whether it's valid.
func hexValue(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	}
	return 0, false
}

// queryArg represents a parsed query argument value
// isBoolean=true means the arg had no "=" sign (e.g., ?foo)
type queryArg struct {
	key       string
	value     string
	isBoolean bool
}

// parseQueryArg splits one "&"-separated part of a query string. It reports
// false for a part whose decoded key is empty, which nginx drops.
func parseQueryArg(part string) (queryArg, bool) {
	key, value, hasValue := strings.Cut(part, "=")
	key = unescapeURI(key)
	if key == "" {
		return queryArg{}, false
	}
	if !hasValue {
		return queryArg{key: key, isBoolean: true}, true
	}
	return queryArg{key: key, value: unescapeURI(value)}, true
}

// parseQueryString parses a query string the way ngx.decode_args and
// ngx.req.get_post_args do. The limit counts every "&"-terminated part, even
// the ones that are dropped for an empty key, and reports truncation as soon
// as the count is reached, whether or not anything follows. maxArgs of 0
// means unlimited.
func parseQueryString(rawQuery string, maxArgs int) ([]queryArg, bool) {
	result := make([]queryArg, 0)
	count := 0

	for rest := rawQuery; rest != ""; {
		part, after, terminated := strings.Cut(rest, "&")
		if arg, ok := parseQueryArg(part); ok {
			result = append(result, arg)
		}
		if !terminated {
			break
		}
		count++
		if maxArgs > 0 && count == maxArgs {
			return result, true
		}
		rest = after
	}

	return result, false
}

// parseURIArgs parses a query string the way ngx.req.get_uri_args does, which
// applies its limit differently from parseQueryString: truncation is decided
// up front from the number of "&" separators, and only args that are kept
// count toward the limit.
func parseURIArgs(rawQuery string, maxArgs int) ([]queryArg, bool) {
	result := make([]queryArg, 0)
	truncated := maxArgs > 0 && strings.Count(rawQuery, "&")+1 > maxArgs

	for part := range strings.SplitSeq(rawQuery, "&") {
		if maxArgs > 0 && len(result) == maxArgs {
			break
		}
		if arg, ok := parseQueryArg(part); ok {
			result = append(result, arg)
		}
	}

	return result, truncated
}

// normalizeURIPath applies nginx's $uri normalization to a decoded path:
// runs of slashes are merged and "." and ".." segments are resolved. It
// reports false when ".." climbs above the root, which nginx answers with a
// 400; the returned path then stops at the root.
func normalizeURIPath(p string) (string, bool) {
	if !strings.HasPrefix(p, "/") || !strings.Contains(p, "//") && !strings.Contains(p, "/.") {
		return p, true
	}

	const (
		usual = iota
		slash
		dot
		dotDot
	)

	out := make([]byte, 0, len(p))
	ok := true
	// drops a trailing "/.." along with the segment before it
	parent := func() {
		end := len(out) - 4
		if end < 0 {
			ok = false
			end = 0
		}
		for end > 0 && out[end] != '/' {
			end--
		}
		out = out[:end+1]
	}

	state := usual
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch {
		case c == '/' && state == usual:
			out = append(out, c)
			state = slash
		case c == '/' && state == slash:
		case c == '/' && state == dot:
			out = out[:len(out)-1]
			state = slash
		case c == '/' && state == dotDot:
			parent()
			state = slash
		case c == '.' && state == slash:
			out = append(out, c)
			state = dot
		case c == '.' && state == dot:
			out = append(out, c)
			state = dotDot
		default:
			out = append(out, c)
			state = usual
		}
	}

	switch state {
	case dot:
		out = out[:len(out)-1]
	case dotDot:
		parent()
	}

	return string(out), ok
}

// unsafeURIPath reports whether a path has a ".." segment or a NUL byte, the
// conditions under which nginx refuses a subrequest URI.
func unsafeURIPath(p string) bool {
	if p == ".." || strings.HasPrefix(p, "../") || strings.HasSuffix(p, "/..") {
		return true
	}
	return strings.Contains(p, "/../") || strings.Contains(p, "\x00")
}

// rawQueryArg is nginx's $arg_NAME lookup: the first "name=value" pair whose
// name matches without regard to case, with the value left undecoded. A name
// with no "=" does not count.
func rawQueryArg(rawQuery, name string) (string, bool) {
	for part := range strings.SplitSeq(rawQuery, "&") {
		if key, value, ok := strings.Cut(part, "="); ok && asciiEqualFold(key, name) {
			return value, true
		}
	}
	return "", false
}

// asciiEqualFold compares bytes, folding case for A-Z only. strings.EqualFold
// would also match Unicode look-alikes such as the Kelvin sign for "k".
func asciiEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if 'A' <= x && x <= 'Z' {
			x += 'a' - 'A'
		}
		if 'A' <= y && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}
