package cas

import (
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"
)

const jsWhitespaceClassItems = `\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

const jsDotClass = `[^\n\r\x{2028}\x{2029}]`

func translateJSRegex(source string) string {
	var out strings.Builder
	inClass := false
	runes := []rune(source)
	for i := 0; i < len(runes); i++ {
		char := runes[i]
		if char == '\\' && i+1 < len(runes) {
			next := runes[i+1]
			switch next {
			case 's':
				if inClass {
					out.WriteString(jsWhitespaceClassItems)
				} else {
					out.WriteString("[" + jsWhitespaceClassItems + "]")
				}
				i++
				continue
			case 'd':
				if inClass {
					out.WriteString("0-9")
				} else {
					out.WriteString("[0-9]")
				}
				i++
				continue
			case 'u':
				if i+5 < len(runes) {
					out.WriteString(`\x{` + string(runes[i+2:i+6]) + `}`)
					i += 5
					continue
				}
			}
			out.WriteRune(char)
			out.WriteRune(next)
			i++
			continue
		}
		if inClass {
			if char == ']' {
				inClass = false
			}
			out.WriteRune(char)
			continue
		}
		switch char {
		case '[':
			inClass = true
			out.WriteRune(char)
		case '.':
			out.WriteString(jsDotClass)
		default:
			if char > 0x7f {
				out.WriteString(`\x{` + strconv.FormatInt(int64(char), 16) + `}`)
			} else {
				out.WriteRune(char)
			}
		}
	}
	return out.String()
}

type lexerSpec struct {
	rules      []*regexp.Regexp
	lookaheads []*regexp.Regexp
	tokens     []string
	texts      []string
	slices     [][2]int
	flex       bool
}

func splitLookahead(source string) (string, string) {
	start := strings.Index(source, "(?=")
	if start < 0 {
		return source, ""
	}
	depth := 0
	inClass := false
	for i := start; i < len(source); i++ {
		switch char := source[i]; {
		case char == '\\':
			i++
		case inClass:
			if char == ']' {
				inClass = false
			}
		case char == '[':
			inClass = true
		case char == '(':
			depth++
		case char == ')':
			depth--
			if depth == 0 {
				return source[:start] + source[i+1:], "^(?:" + source[start+3:i] + ")"
			}
		}
	}
	return source, ""
}

func newLexerSpec(sources, tokens, texts []string, slices [][2]int, flex bool) *lexerSpec {
	spec := &lexerSpec{tokens: tokens, texts: texts, slices: slices, flex: flex}
	for _, source := range sources {
		main, lookahead := splitLookahead(source)
		spec.rules = append(spec.rules, regexp.MustCompile(translateJSRegex(main)))
		if lookahead == "" {
			spec.lookaheads = append(spec.lookaheads, nil)
		} else {
			spec.lookaheads = append(spec.lookaheads, regexp.MustCompile(translateJSRegex(lookahead)))
		}
	}
	return spec
}

var (
	mathLexerOnce   sync.Once
	mathLexerSpec   *lexerSpec
	customLexerOnce sync.Once
	customLexerSpec *lexerSpec
	unitLexerOnce   sync.Once
	unitLexerSpec   *lexerSpec
)

func mathLexer() *lexerSpec {
	mathLexerOnce.Do(func() {
		mathLexerSpec = newLexerSpec(mathParserLexerRuleSources, mathParserLexerRuleTokens, mathParserLexerRuleTexts, mathParserLexerRuleSlices, mathParserLexerFlex)
	})
	return mathLexerSpec
}

func customLexer() *lexerSpec {
	customLexerOnce.Do(func() {
		customLexerSpec = newLexerSpec(customParserLexerRuleSources, customParserLexerRuleTokens, customParserLexerRuleTexts, customParserLexerRuleSlices, customParserLexerFlex)
	})
	return customLexerSpec
}

func unitLexer() *lexerSpec {
	unitLexerOnce.Do(func() {
		unitLexerSpec = newLexerSpec(unitParserLexerRuleSources, unitParserLexerRuleTokens, unitParserLexerRuleTexts, unitParserLexerRuleSlices, unitParserLexerFlex)
	})
	return unitLexerSpec
}

type lexerLocation struct {
	firstLine   int
	lastLine    int
	firstColumn int
	lastColumn  int
}

type lexer struct {
	spec         *lexerSpec
	input        string
	done         bool
	yytext       string
	match        string
	matched      string
	yylineno     int
	yylloc       lexerLocation
	symbolLexer  func(text string) string
	lexicalError func(message string)
}

func newLexer(spec *lexerSpec, input string) *lexer {
	return &lexer{
		spec:   spec,
		input:  input,
		yylloc: lexerLocation{firstLine: 1, lastLine: 1},
	}
}

func utf16Units(s string) []uint16 {
	return utf16.Encode([]rune(s))
}

func utf16String(units []uint16) string {
	return string(utf16.Decode(units))
}

func jsSubstr(units []uint16, start, length int) []uint16 {
	if start < 0 {
		start += len(units)
		if start < 0 {
			start = 0
		}
	}
	if start > len(units) {
		start = len(units)
	}
	end := start + length
	if end > len(units) {
		end = len(units)
	}
	if end < start {
		end = start
	}
	return units[start:end]
}

func removeNewlines(s string) string {
	return strings.ReplaceAll(s, "\n", "")
}

func (l *lexer) pastInput() string {
	matched := utf16Units(l.matched)
	match := utf16Units(l.match)
	past := matched[:len(matched)-len(match)]
	prefix := ""
	if len(past) > 20 {
		prefix = "..."
	}
	return prefix + removeNewlines(utf16String(jsSubstr(past, -20, 20)))
}

func (l *lexer) upcomingInput() string {
	next := utf16Units(l.match)
	if len(next) < 20 {
		next = append(append([]uint16{}, next...), jsSubstr(utf16Units(l.input), 0, 20-len(next))...)
	}
	suffix := ""
	if len(next) > 20 {
		suffix = "..."
	}
	return removeNewlines(utf16String(jsSubstr(next, 0, 20)) + suffix)
}

func (l *lexer) showPosition() string {
	pre := l.pastInput()
	return pre + l.upcomingInput() + "\n" + strings.Repeat("-", utf16Length(pre)) + "^"
}

func isLineTerminator(r rune) bool {
	return r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029
}

func lineSegments(text string) []string {
	runes := []rune(text)
	var segments []string
	i := 0
	for i < len(runes) {
		if runes[i] != '\r' && runes[i] != '\n' {
			i++
			continue
		}
		start := i
		if runes[i] == '\r' && i+1 < len(runes) && runes[i+1] == '\n' {
			i += 2
		} else {
			i++
		}
		for i < len(runes) && !isLineTerminator(runes[i]) {
			i++
		}
		segments = append(segments, string(runes[start:i]))
	}
	return segments
}

func leadingNewlineLength(segment string) int {
	length := 0
	if strings.HasPrefix(segment, "\r") {
		length++
		segment = segment[1:]
	}
	if strings.HasPrefix(segment, "\n") {
		length++
	}
	return length
}

func (l *lexer) consume(text string, rule int) string {
	lines := lineSegments(text)
	if len(lines) > 0 {
		l.yylineno += len(lines)
	}
	location := lexerLocation{
		firstLine:   l.yylloc.lastLine,
		lastLine:    l.yylineno + 1,
		firstColumn: l.yylloc.lastColumn,
	}
	if len(lines) > 0 {
		last := lines[len(lines)-1]
		location.lastColumn = utf16Length(last) - leadingNewlineLength(last)
	} else {
		location.lastColumn = l.yylloc.lastColumn + utf16Length(text)
	}
	l.yylloc = location
	l.yytext += text
	l.match += text
	l.input = l.input[len(text):]
	l.matched += text

	token := l.spec.tokens[rule]
	if override := l.spec.texts[rule]; override != "" {
		l.yytext = override
	}
	if slice := l.spec.slices[rule]; slice != [2]int{} {
		units := utf16Units(l.yytext)
		end := len(units) - slice[1]
		if end < slice[0] {
			end = slice[0]
		}
		l.yytext = utf16String(units[slice[0]:end])
	}
	if token == "@SYMBOL" {
		token = l.symbolLexer(l.yytext)
	}
	if l.done && l.input != "" {
		l.done = false
	}
	return token
}

const lexerEOF = "\x00EOF"

func (l *lexer) next() string {
	if l.done {
		return lexerEOF
	}
	if l.input == "" {
		l.done = true
	}

	l.yytext = ""
	l.match = ""

	matchLength := -1
	matchRule := -1
	for index, rule := range l.spec.rules {
		location := rule.FindStringIndex(l.input)
		if location == nil {
			continue
		}
		if lookahead := l.spec.lookaheads[index]; lookahead != nil && !lookahead.MatchString(l.input[location[1]:]) {
			continue
		}
		if matchRule < 0 || location[1] > matchLength {
			matchLength = location[1]
			matchRule = index
			if !l.spec.flex {
				break
			}
		}
	}
	if matchRule >= 0 {
		return l.consume(l.input[:matchLength], matchRule)
	}
	if l.input == "" {
		return lexerEOF
	}
	l.lexicalError("Lexical error on line " + strconv.Itoa(l.yylineno+1) + ". Unrecognized text.\n" + l.showPosition())
	return ""
}

func (l *lexer) lex() string {
	for {
		if token := l.next(); token != "" {
			return token
		}
	}
}
