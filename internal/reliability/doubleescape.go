package reliability

import (
	"encoding/json"
	"path"
	"regexp"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

// DoubleEscapePolicy enables a narrow, opt-in correction for one model
// failure signature: a whole multi-line file emitted on a single line, with
// literal backslash-n sequences where line breaks belong, inside a JSON
// string value (for example a file writer's "content" argument). Observed on
// Qwen2.5-7B-Instruct-AWQ via vLLM's Hermes tool parser (Operation
// Ascension, 4 of 20 championship tasks, every arm).
//
// It is disabled by default because a general unescape corrupts intentional
// escapes. Tools and Fields must both be explicitly allowlisted; only
// top-level string fields are considered. The correction abstains unless all
// of the following hold (Operation Ascension adversarial corpus,
// testdata/escape_corpus.json):
//
//   - the value contains no real line break (a value that already has line
//     breaks is not the failure signature; its \n is likely intentional);
//   - every backslash is followed by n, t or r (any other escape or a doubled
//     backslash suggests a regex, raw string, path or nested serialization);
//   - no escape sits inside a quoted region ('…', "…", `…`), where \n is
//     normally an intended string escape;
//   - the value does not look like a Windows path (drive letter, or two
//     consecutive backslash-separated name segments) or a regular expression
//     (an escape directly next to / [ ] | ^ * + ?);
//   - every \n escape sits where a line break plausibly was: not directly
//     after a space or tab (trailing whitespace before a real line break is
//     rare; prose that mentions an escape writes " \n") and not directly
//     before a single space followed by a letter or digit (prose continues
//     " is …"; indentation is two or more spaces or a tab). Release
//     candidate R-5: this removes every single-line false repair seen in the
//     final-qualification and fresh corpora without losing a live task win;
//   - a value with a single \n escape (a two-line file, the common live
//     case) is eligible only when that break follows a block opener (: { (
//     [ , or =>) and is followed by indentation (two or more spaces or a
//     tab) and a non-space character, as in "def f():\n    return 1".
//     A lone escape anywhere else is far more often a mention in a comment,
//     docstring or table than a collapsed file;
//   - when Extensions is set, the sibling PathField argument ends in one of
//     them.
//
// The rewrite is \n → LF, \t → TAB, \r → CR, applied only to that field.
// It cannot establish that the result is what the model meant; it makes the
// value consistent with the signature above. The original schema is
// validated afterwards as usual.
type DoubleEscapePolicy struct {
	Tools  map[string]bool
	Fields map[string]bool
	// PathField names the sibling argument holding the target file path
	// (default "path"). Used only when Extensions is non-empty.
	PathField string
	// Extensions, when non-empty, restricts the correction to files whose
	// path ends in one of these (lower-case, with dot), e.g. ".py".
	Extensions map[string]bool
}

func (p *DoubleEscapePolicy) enabled() bool {
	return p != nil && len(p.Tools) > 0 && len(p.Fields) > 0
}

func (p *DoubleEscapePolicy) allows(tool string) bool {
	return p.enabled() && p.Tools[tool]
}

// repairDoubleEscaped returns repaired arguments and a record when one or
// more allowlisted top-level string fields changed.
func repairDoubleEscaped(tool string, args []byte, p *DoubleEscapePolicy) ([]byte, *parser.RepairRecord, bool) {
	if !p.allows(tool) {
		return args, nil, false
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(args, &obj); err != nil {
		return args, nil, false
	}
	if len(p.Extensions) > 0 && !p.extensionAllowed(obj) {
		return args, nil, false
	}
	changed := false
	for field, raw := range obj {
		if !p.Fields[field] {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			continue
		}
		if !eligibleDoubleEscaped(s) {
			continue
		}
		s = strings.ReplaceAll(s, `\n`, "\n")
		s = strings.ReplaceAll(s, `\t`, "\t")
		s = strings.ReplaceAll(s, `\r`, "\r")
		b, err := json.Marshal(s)
		if err != nil {
			continue
		}
		obj[field] = b
		changed = true
	}
	if !changed {
		return args, nil, false
	}
	out, err := json.Marshal(obj)
	if err != nil {
		return args, nil, false
	}
	rec := &parser.RepairRecord{
		Level: parser.R1Deterministic, Kind: "double_escaped_string_breaks",
		BeforeLen: len(args), AfterLen: len(out),
	}
	return out, rec, true
}

func (p *DoubleEscapePolicy) extensionAllowed(obj map[string]json.RawMessage) bool {
	field := p.PathField
	if field == "" {
		field = "path"
	}
	var target string
	if raw, ok := obj[field]; !ok || json.Unmarshal(raw, &target) != nil {
		return false
	}
	return p.Extensions[strings.ToLower(path.Ext(strings.ReplaceAll(target, `\`, "/")))]
}

// eligibleDoubleEscaped applies every abstention rule documented on
// DoubleEscapePolicy.
func eligibleDoubleEscaped(s string) bool {
	if !strings.Contains(s, `\n`) || strings.ContainsAny(s, "\n\r") {
		return false
	}
	if ambiguousEscapes(s) || windowsPathLike.MatchString(s) || escapeNextToRegexSyntax(s) || proseAroundBreak(s) {
		return false
	}
	if strings.Count(s, `\n`) == 1 && !blockBoundaryBreak(s) {
		return false
	}
	return !escapeInsideQuotes(s)
}

// escapeNextToRegexSyntax reports an escape that looks like part of a
// regular expression: directly preceded by [ | ^ or a lone /, or directly
// followed by ] | * + ? or a lone / (/\n/, [^\n]+, \r\n|\n). Comment
// delimiters (// and /* */) next to a line break are normal in collapsed
// source and do not count. When regex-shaped, the correction abstains.
func escapeNextToRegexSyntax(s string) bool {
	for i := 0; i+1 < len(s); i++ {
		if s[i] != '\\' {
			continue
		}
		if i > 0 {
			switch p := s[i-1]; {
			case p == '[' || p == '|' || p == '^':
				return true
			case p == '/' && !(i > 1 && (s[i-2] == '*' || s[i-2] == '/')):
				return true
			}
		}
		if i+2 < len(s) {
			switch n := s[i+2]; {
			case n == ']' || n == '|' || n == '*' || n == '+' || n == '?':
				return true
			case n == '/' && !(i+3 < len(s) && (s[i+3] == '/' || s[i+3] == '*')):
				return true
			}
		}
		i++
	}
	return false
}

// proseAroundBreak reports a \n escape that reads as a mention in running
// text rather than a collapsed line break: preceded by a space or tab, or
// followed by exactly one space and then a letter or digit.
func proseAroundBreak(s string) bool {
	for i := 0; i+1 < len(s); i++ {
		if s[i] != '\\' {
			continue
		}
		if s[i+1] != 'n' {
			i++
			continue
		}
		if i > 0 && (s[i-1] == ' ' || s[i-1] == '\t') {
			return true
		}
		if i+3 < len(s) && s[i+2] == ' ' && isAlnumOrNonASCII(s[i+3]) {
			return true
		}
		i++
	}
	return false
}

// blockBoundaryBreak reports whether the only \n escape in s separates a
// block opener from an indented line.
func blockBoundaryBreak(s string) bool {
	i := strings.Index(s, `\n`)
	before := strings.TrimRight(s[:i], " \t")
	if before == "" {
		return false
	}
	opener := strings.HasSuffix(before, "=>") || strings.ContainsRune(":{([,", rune(before[len(before)-1]))
	if !opener {
		return false
	}
	after := s[i+2:]
	if strings.HasPrefix(after, `\t`) {
		after = strings.TrimLeft(after[2:], " ")
		return after != "" && after[0] != '\\'
	}
	n := len(after) - len(strings.TrimLeft(after, " "))
	return n >= 2 && n < len(after)
}

func isAlnumOrNonASCII(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80
}

// ambiguousEscapes reports a backslash followed by anything other than n, t
// or r, a doubled backslash, or a trailing backslash.
func ambiguousEscapes(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			continue
		}
		if i+1 >= len(s) {
			return true
		}
		switch s[i+1] {
		case 'n', 't', 'r':
			i++
		default:
			return true
		}
	}
	return false
}

// windowsPathLike matches a standalone drive prefix followed by a name
// (C:\new, but not the "x:\n    " of Python or "b:\n" of YAML) or two
// consecutive backslash-separated name segments of two or more characters
// (data\new\report.csv). Code emitted on one line has \n followed by
// whitespace, punctuation or another \n far more often than by a
// multi-character name and another backslash; when it does, the correction
// abstains (a missed repair, not a wrong one).
var windowsPathLike = regexp.MustCompile(`(?:^|[^\w])[A-Za-z]:\\[\w.-]{2,}|[\w.-]\\[\w.-]{2,}\\[\w.-]`)

// escapeInsideQuotes scans the escaped text with a minimal lexer that tracks
// single, double and backtick quotes, and reports whether any backslash
// escape occurs inside a quoted region. Unbalanced quotes leave the scanner
// "inside", which makes the correction abstain.
func escapeInsideQuotes(s string) bool {
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\':
			if quote != 0 {
				return true
			}
			i++ // the escape letter itself
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'' || c == '`':
			quote = c
		}
	}
	return false
}
