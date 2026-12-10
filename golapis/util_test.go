package golapis

import (
	"reflect"
	"testing"
)

func TestParseQueryString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []queryArg
	}{
		{
			name:     "empty string",
			input:    "",
			expected: []queryArg{},
		},
		{
			name:  "single boolean arg",
			input: "foo",
			expected: []queryArg{
				{key: "foo", value: "", isBoolean: true},
			},
		},
		{
			name:  "multiple boolean args",
			input: "hello&world",
			expected: []queryArg{
				{key: "hello", value: "", isBoolean: true},
				{key: "world", value: "", isBoolean: true},
			},
		},
		{
			name:  "single key=value",
			input: "foo=bar",
			expected: []queryArg{
				{key: "foo", value: "bar", isBoolean: false},
			},
		},
		{
			name:  "empty value with equals",
			input: "foo=",
			expected: []queryArg{
				{key: "foo", value: "", isBoolean: false},
			},
		},
		{
			name:  "mixed boolean and value",
			input: "bool&empty=&value=foo",
			expected: []queryArg{
				{key: "bool", value: "", isBoolean: true},
				{key: "empty", value: "", isBoolean: false},
				{key: "value", value: "foo", isBoolean: false},
			},
		},
		{
			name:  "multiple values same key",
			input: "x=a&x=b&x=c",
			expected: []queryArg{
				{key: "x", value: "a", isBoolean: false},
				{key: "x", value: "b", isBoolean: false},
				{key: "x", value: "c", isBoolean: false},
			},
		},
		{
			name:  "mixed types same key",
			input: "x&x=a&x",
			expected: []queryArg{
				{key: "x", value: "", isBoolean: true},
				{key: "x", value: "a", isBoolean: false},
				{key: "x", value: "", isBoolean: true},
			},
		},
		{
			name:  "url encoded value",
			input: "name=hello%20world",
			expected: []queryArg{
				{key: "name", value: "hello world", isBoolean: false},
			},
		},
		{
			name:  "url encoded key",
			input: "hello%20world=value",
			expected: []queryArg{
				{key: "hello world", value: "value", isBoolean: false},
			},
		},
		{
			name:  "special characters encoded",
			input: "tag=%26special&other=%3D%3D",
			expected: []queryArg{
				{key: "tag", value: "&special", isBoolean: false},
				{key: "other", value: "==", isBoolean: false},
			},
		},
		{
			name:  "empty parts ignored",
			input: "foo&&bar&",
			expected: []queryArg{
				{key: "foo", value: "", isBoolean: true},
				{key: "bar", value: "", isBoolean: true},
			},
		},
		{
			name:  "value with equals sign",
			input: "equation=1%2B1=2",
			expected: []queryArg{
				{key: "equation", value: "1+1=2", isBoolean: false},
			},
		},
		{
			name:  "malformed escapes kept literally",
			input: "a=100%+x%20y&b=%zz&c=%4&%=1",
			expected: []queryArg{
				{key: "a", value: "100% x y"},
				{key: "b", value: "%zz"},
				{key: "c", value: "%4"},
				{key: "%", value: "1"},
			},
		},
		{
			name:  "empty keys dropped",
			input: "=x&a=1&=",
			expected: []queryArg{
				{key: "a", value: "1"},
			},
		},
		{
			name:  "plus decoded as space",
			input: "msg=hello+world",
			expected: []queryArg{
				{key: "msg", value: "hello world", isBoolean: false},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, truncated := parseQueryString(tt.input, 0)
			if truncated {
				t.Errorf("parseQueryString(%q) unexpectedly truncated", tt.input)
			}
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("parseQueryString(%q)\ngot:  %+v\nwant: %+v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestParseQueryStringMaxArgs(t *testing.T) {
	result, truncated := parseQueryString("a=1&b=2&c=3", 2)
	expected := []queryArg{
		{key: "a", value: "1", isBoolean: false},
		{key: "b", value: "2", isBoolean: false},
	}
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("parseQueryString max args\ngot:  %+v\nwant: %+v", result, expected)
	}
	if !truncated {
		t.Errorf("parseQueryString expected truncated=true")
	}
}

func TestEscapeURIType2(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "alphanumeric unchanged",
			input:    "ABCxyz123",
			expected: "ABCxyz123",
		},
		{
			name:     "unreserved chars unchanged",
			input:    "hello-world_test.txt~",
			expected: "hello-world_test.txt~",
		},
		{
			name:     "space escaped",
			input:    "hello world",
			expected: "hello%20world",
		},
		{
			name:     "special chars escaped",
			input:    "a=b&c=d",
			expected: "a%3Db%26c%3Dd",
		},
		{
			name:     "slash escaped",
			input:    "path/to/file",
			expected: "path%2Fto%2Ffile",
		},
		{
			name:     "unicode escaped",
			input:    "café",
			expected: "caf%C3%A9",
		},
		{
			name:     "percent escaped",
			input:    "100%",
			expected: "100%25",
		},
		{
			name:     "question mark escaped",
			input:    "what?",
			expected: "what%3F",
		},
		{
			name:     "hash escaped",
			input:    "#anchor",
			expected: "%23anchor",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := escapeURI(tt.input, 2)
			if result != tt.expected {
				t.Errorf("escapeURI(%q, 2) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestEscapeURIType0(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "alphanumeric unchanged",
			input:    "ABCxyz123",
			expected: "ABCxyz123",
		},
		{
			name:     "space escaped",
			input:    "hello world",
			expected: "hello%20world",
		},
		{
			name:     "special chars NOT escaped",
			input:    "a=b&c/d:e@f!g",
			expected: "a=b&c/d:e@f!g",
		},
		{
			name:     "question mark escaped",
			input:    "what?",
			expected: "what%3F",
		},
		{
			name:     "hash escaped",
			input:    "#anchor",
			expected: "%23anchor",
		},
		{
			name:     "percent escaped",
			input:    "100%",
			expected: "100%25",
		},
		{
			name:     "control chars escaped",
			input:    "hello\tworld\n",
			expected: "hello%09world%0A",
		},
		{
			name:     "high bytes escaped",
			input:    "café",
			expected: "caf%C3%A9",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := escapeURI(tt.input, 0)
			if result != tt.expected {
				t.Errorf("escapeURI(%q, 0) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestUnescapeURI(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "no escapes",
			input:    "hello world",
			expected: "hello world",
		},
		{
			name:     "space from %20",
			input:    "hello%20world",
			expected: "hello world",
		},
		{
			name:     "plus as space",
			input:    "hello+world",
			expected: "hello world",
		},
		{
			name:     "mixed %20 and plus",
			input:    "b%20r56+7",
			expected: "b r56 7",
		},
		{
			name:     "lowercase hex",
			input:    "%2f%2F",
			expected: "//",
		},
		{
			name:     "invalid sequence - single %",
			input:    "100%",
			expected: "100%",
		},
		{
			name:     "invalid sequence - non-hex",
			input:    "%zz",
			expected: "%zz",
		},
		{
			name:     "invalid sequence - partial hex",
			input:    "%2",
			expected: "%2",
		},
		{
			name:     "mixed valid and invalid",
			input:    "try %search%%20%again%",
			expected: "try %search% %again%",
		},
		{
			name:     "all special chars",
			input:    "%3F%23%26%3D",
			expected: "?#&=",
		},
		{
			name:     "null byte",
			input:    "%00",
			expected: "\x00",
		},
		{
			name:     "high bytes (unicode)",
			input:    "caf%C3%A9",
			expected: "café",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := unescapeURI(tt.input)
			if result != tt.expected {
				t.Errorf("unescapeURI(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// Expected values are what OpenResty 1.31.9.1 returns: decode_args and
// get_post_args count dropped parts toward the limit, get_uri_args does not.
func TestQueryArgLimits(t *testing.T) {
	keys := func(args []queryArg) string {
		out := ""
		for _, arg := range args {
			out += arg.key
		}
		return out
	}

	tests := []struct {
		input        string
		max          int
		keys         string
		truncated    bool
		uriKeys      string
		uriTruncated bool
	}{
		{"a=1&b=2&c=3", 2, "ab", true, "ab", true},
		{"a=1&b=2", 2, "ab", false, "ab", false},
		{"a=1&b=2&", 2, "ab", true, "ab", true},
		{"a=1&", 1, "a", true, "a", true},
		{"a=1", 1, "a", false, "a", false},
		{"&&a=1&b=2", 2, "", true, "ab", true},
		{"=x&a=1&b=2", 2, "a", true, "ab", true},
		{"=x&=y&a=1", 3, "a", false, "a", false},
		{"&&&a=1", 3, "", true, "a", true},
		{"a&b&c", 1, "a", true, "a", true},
		{"a=1&b=2&c=3", 0, "abc", false, "abc", false},
	}

	for _, tt := range tests {
		args, truncated := parseQueryString(tt.input, tt.max)
		if keys(args) != tt.keys || truncated != tt.truncated {
			t.Errorf("parseQueryString(%q, %d) = %q, %v; want %q, %v",
				tt.input, tt.max, keys(args), truncated, tt.keys, tt.truncated)
		}

		args, truncated = parseURIArgs(tt.input, tt.max)
		if keys(args) != tt.uriKeys || truncated != tt.uriTruncated {
			t.Errorf("parseURIArgs(%q, %d) = %q, %v; want %q, %v",
				tt.input, tt.max, keys(args), truncated, tt.uriKeys, tt.uriTruncated)
		}
	}
}

// Inputs are decoded paths. Expected values up to "/a/b/...." are $uri from
// nginx 1.31.9 for the same path; nginx rejects the rest with a 400.
func TestNormalizeURIPath(t *testing.T) {
	tests := [][2]string{
		{"/", "/"},
		{"//", "/"},
		{"///a", "/a"},
		{"/a//b///c", "/a/b/c"},
		{"/a/./b", "/a/b"},
		{"/a/../b", "/b"},
		{"/a/b/..", "/a/"},
		{"/a/b/../", "/a/"},
		{"/a/b/.", "/a/b/"},
		{"/a/b/./", "/a/b/"},
		{"/a/..", "/"},
		{"/.", "/"},
		{"/./", "/"},
		{"/.a", "/.a"},
		{"/..a", "/..a"},
		{"/a./b", "/a./b"},
		{"/a../b", "/a../b"},
		{"/a/.../b", "/a/.../b"},
		{"/a/..b/c", "/a/..b/c"},
		{"/a/b..", "/a/b.."},
		{"/a/.b/..", "/a/"},
		{"//admin/../secret", "/secret"},
		{"/a b/./c", "/a b/c"},
		{"/a/..;/b", "/a/..;/b"},
		{"/a/b/c/../../d", "/a/d"},
		{"/a/?/../b", "/a/b"},
		{"/a/..?", "/a/..?"},
		{"/a/.#/b", "/a/.#/b"},
		{"/a/%/./b", "/a/%/b"},
		{"/a/b//", "/a/b/"},
		{"/a/.//b", "/a/b"},
		{"/a/..//b", "/b"},
		{"/a/b/....", "/a/b/...."},
		{"*", "*"},
		{"", ""},
		{"/..", "/"},
		{"/../a", "/a"},
		{"/a/b/../../../d", "/d"},
	}

	for _, tt := range tests {
		if got, _ := normalizeURIPath(tt[0]); got != tt[1] {
			t.Errorf("normalizeURIPath(%q) = %q, want %q", tt[0], got, tt[1])
		}
	}

	for path, want := range map[string]bool{
		"/a/..":           true,
		"/a/b/../..":      true,
		"/..":             false,
		"/../a":           false,
		"/a/../..":        false,
		"/a/b/../../../d": false,
		"/a/../../b/c":    false,
	} {
		if _, ok := normalizeURIPath(path); ok != want {
			t.Errorf("normalizeURIPath(%q) ok = %v, want %v", path, ok, want)
		}
	}
}

func TestRawQueryArgFoldsASCIIOnly(t *testing.T) {
	tests := []struct {
		query, name, want string
		found             bool
	}{
		{"\u212a=wrong&k=right", "k", "right", true},
		{"\u017f=wrong&S=right", "s", "right", true},
		{"\u212a=only", "k", "", false},
		{"KEY=1", "key", "1", true},
		{"\u00c9=upper", "\u00e9", "", false},
		{"\u00e9=same", "\u00e9", "same", true},
	}
	for _, tt := range tests {
		got, found := rawQueryArg(tt.query, tt.name)
		if got != tt.want || found != tt.found {
			t.Errorf("rawQueryArg(%q, %q) = %q, %v; want %q, %v", tt.query, tt.name, got, found, tt.want, tt.found)
		}
	}
}
