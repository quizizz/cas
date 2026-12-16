package grading

import (
	"math"
	"regexp"
	"strconv"
	"unicode/utf16"
)

func utf16Units(text string) []uint16 {
	return utf16.Encode([]rune(text))
}

const (
	tokenDelimiter = iota
	tokenNumber
	tokenSymbol
)

var mathDelimiters = map[string]bool{
	",": true, "(": true, ")": true, "[": true, "]": true, "{": true, "}": true, "\"": true, "'": true, ";": true,
	"+": true, "-": true, "*": true, ".*": true, "/": true, "./": true, "%": true, "^": true, ".^": true, "~": true,
	"!": true, "&": true, "|": true, "^|": true, "=": true, ":": true, "?": true, "==": true, "!=": true, "<": true,
	">": true, "<=": true, ">=": true, "<<": true, ">>": true, ">>>": true,
}

var mathNamedDelimiters = map[string]bool{"mod": true, "to": true, "in": true, "and": true, "xor": true, "or": true, "not": true}

var mathReservedSymbols = map[string]bool{"true": true, "false": true, "null": true, "undefined": true, "NaN": true, "Infinity": true}

var scopeOnlySymbol = regexp.MustCompile(`^[xy][xy0-9]*$`)

type mathState struct {
	text    []uint16
	index   int
	token   string
	kind    int
	nesting int
}

type mathError struct {
	message string
}

func mathFail(message string) {
	panic(&mathError{message: message})
}

func (s *mathState) char(offset int) string {
	position := s.index + offset
	if position < 0 || position >= len(s.text) {
		return ""
	}
	return string(rune(s.text[position]))
}

func (s *mathState) chars(length int) string {
	end := s.index + length
	if end > len(s.text) {
		end = len(s.text)
	}
	out := ""
	for i := s.index; i < end; i++ {
		out += string(rune(s.text[i]))
	}
	return out
}

func isMathDigit(c string) bool {
	return c != "" && c[0] >= '0' && c[0] <= '9' && len(c) == 1
}

func isMathAlpha(c string) bool {
	if c == "" {
		return false
	}
	r := []rune(c)[0]
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_', r == '$':
		return true
	case r >= 0xC0 && r <= 0x2AF, r >= 0x370 && r <= 0x3FF, r >= 0x2100 && r <= 0x214F:
		return true
	case r >= 0xD800 && r <= 0xDFFF:
		unsupportedCase("surrogate character in a graph equation")
	}
	return false
}

func (s *mathState) next() {
	s.kind = tokenDelimiter
	s.token = ""
	for {
		c := s.char(0)
		if c == "#" {
			unsupportedCase("comment in a graph equation")
		}
		if c == " " || c == "\t" || (c == "\n" && s.nesting > 0) {
			s.index++
			continue
		}
		break
	}
	c1 := s.char(0)
	if c1 == "" {
		return
	}
	if c1 == "\n" {
		unsupportedCase("multi-line graph equation")
	}
	c2 := s.chars(2)
	c3 := s.chars(3)
	if len(c3) == 3 && mathDelimiters[c3] {
		s.token = c3
		s.index += 3
		return
	}
	if len(c2) == 2 && mathDelimiters[c2] {
		s.token = c2
		s.index += 2
		return
	}
	if mathDelimiters[c1] {
		s.token = c1
		s.index++
		return
	}
	if isMathDigit(c1) || c1 == "." {
		s.kind = tokenNumber
		if c2 == "0b" || c2 == "0o" || c2 == "0x" {
			unsupportedCase("radix literal in a graph equation")
		}
		if c1 == "." {
			s.token += "."
			s.index++
			if !isMathDigit(s.char(0)) {
				s.kind = tokenDelimiter
				return
			}
		} else {
			for isMathDigit(s.char(0)) {
				s.token += s.char(0)
				s.index++
			}
			if s.char(0) == "." && s.char(1) != "/" && s.char(1) != "*" && s.char(1) != "^" {
				s.token += "."
				s.index++
			}
		}
		for isMathDigit(s.char(0)) {
			s.token += s.char(0)
			s.index++
		}
		if s.char(0) == "E" || s.char(0) == "e" {
			following := s.char(1)
			if isMathDigit(following) || following == "-" || following == "+" {
				s.token += s.char(0)
				s.index++
				if s.char(0) == "+" || s.char(0) == "-" {
					s.token += s.char(0)
					s.index++
				}
				if !isMathDigit(s.char(0)) {
					mathFail("Digit expected")
				}
				for isMathDigit(s.char(0)) {
					s.token += s.char(0)
					s.index++
				}
				if s.char(0) == "." && s.char(1) != "/" && s.char(1) != "*" && s.char(1) != "^" {
					mathFail("Digit expected")
				}
			} else if following == "." {
				mathFail("Digit expected")
			}
		}
		return
	}
	if isMathAlpha(c1) {
		for isMathAlpha(s.char(0)) || isMathDigit(s.char(0)) {
			s.token += s.char(0)
			s.index++
		}
		if mathNamedDelimiters[s.token] {
			unsupportedCase("named operator " + s.token + " in a graph equation")
		}
		s.kind = tokenSymbol
		return
	}
	mathFail("Syntax error")
}

type mathNode struct {
	op       string
	args     []*mathNode
	number   float64
	name     string
	chain    []string
	implicit bool
}

func (n *mathNode) isConstant() bool { return n.op == "const" }
func (n *mathNode) isOperator() bool {
	switch n.op {
	case "const", "symbol", "paren", "assign", "call", "empty", "chain":
		return false
	}
	return true
}

func (s *mathState) reject(tokens ...string) {
	for _, token := range tokens {
		if s.token == token && s.kind == tokenDelimiter {
			unsupportedCase("operator " + token + " in a graph equation")
		}
	}
}

func (s *mathState) parseStart() *mathNode {
	s.next()
	var node *mathNode
	if s.token == ";" {
		unsupportedCase("block in a graph equation")
	}
	if s.token != "" {
		node = s.parseAssignment()
	}
	if s.token == ";" {
		unsupportedCase("block in a graph equation")
	}
	if node == nil {
		node = &mathNode{op: "empty"}
	}
	if s.token != "" {
		mathFail("Unexpected part")
	}
	return node
}

func (s *mathState) parseAssignment() *mathNode {
	node := s.parseRelationalLevel()
	if s.token == "=" && s.kind == tokenDelimiter {
		if node.op == "symbol" {
			s.next()
			value := s.parseAssignment()
			return &mathNode{op: "assign", name: node.name, args: []*mathNode{value}}
		}
		if node.op == "call" {
			unsupportedCase("function assignment in a graph equation")
		}
		mathFail("Invalid left hand side of assignment operator =")
	}
	return node
}

var relationalOperators = map[string]bool{"==": true, "!=": true, "<": true, ">": true, "<=": true, ">=": true}

func (s *mathState) parseRelationalLevel() *mathNode {
	node := s.parseRelational()
	s.reject("?", "|", "^|", "&")
	return node
}

func (s *mathState) parseRelational() *mathNode {
	params := []*mathNode{s.parseAddSubtractLevel()}
	var names []string
	for s.kind == tokenDelimiter && relationalOperators[s.token] {
		names = append(names, s.token)
		s.next()
		params = append(params, s.parseAddSubtractLevel())
	}
	switch len(params) {
	case 1:
		return params[0]
	case 2:
		return &mathNode{op: names[0], args: params}
	}
	return &mathNode{op: "chain", args: params, chain: names}
}

func (s *mathState) parseAddSubtractLevel() *mathNode {
	node := s.parseAddSubtract()
	s.reject("<<", ">>", ">>>", ":")
	return node
}

func (s *mathState) parseAddSubtract() *mathNode {
	node := s.parseMultiplyDivide()
	for s.kind == tokenDelimiter && (s.token == "+" || s.token == "-") {
		name := s.token
		s.next()
		right := s.parseMultiplyDivide()
		node = &mathNode{op: name, args: []*mathNode{node, right}}
	}
	return node
}

func (s *mathState) parseMultiplyDivide() *mathNode {
	node := s.parseImplicitMultiplication()
	for {
		s.reject(".*", "./")
		if s.kind == tokenDelimiter && (s.token == "*" || s.token == "/") {
			name := s.token
			s.next()
			last := s.parseImplicitMultiplication()
			node = &mathNode{op: name, args: []*mathNode{node, last}}
			continue
		}
		return node
	}
}

func (s *mathState) parseImplicitMultiplication() *mathNode {
	node := s.parseRule2()
	last := node
	for {
		isNumber := s.kind == tokenNumber && !last.isConstant() && !last.isOperator()
		if s.kind == tokenSymbol || isNumber || (s.kind == tokenDelimiter && s.token == "(") {
			last = s.parseRule2()
			node = &mathNode{op: "*", args: []*mathNode{node, last}, implicit: true}
			continue
		}
		return node
	}
}

func rule2Node(node *mathNode) bool {
	if node.isConstant() {
		return true
	}
	return (node.op == "neg" || node.op == "pos") && node.args[0].isConstant()
}

func (s *mathState) parseRule2() *mathNode {
	node := s.parsePercentage()
	last := node
	for s.kind == tokenDelimiter && s.token == "/" && rule2Node(last) {
		first := *s
		s.next()
		if s.kind != tokenNumber {
			*s = first
			break
		}
		second := *s
		s.next()
		if s.kind == tokenSymbol || (s.kind == tokenDelimiter && s.token == "(") {
			*s = second
			last = s.parsePercentage()
			node = &mathNode{op: "/", args: []*mathNode{node, last}}
			continue
		}
		*s = first
		break
	}
	return node
}

func (s *mathState) parsePercentage() *mathNode {
	node := s.parseUnary()
	s.reject("%")
	return node
}

func (s *mathState) parseUnary() *mathNode {
	s.reject("~")
	if s.kind == tokenDelimiter && (s.token == "-" || s.token == "+") {
		op := "neg"
		if s.token == "+" {
			op = "pos"
		}
		s.next()
		return &mathNode{op: op, args: []*mathNode{s.parseUnary()}}
	}
	return s.parsePow()
}

func (s *mathState) parsePow() *mathNode {
	node := s.parseLeftHand()
	s.reject(".^")
	if s.kind == tokenDelimiter && s.token == "^" {
		s.next()
		node = &mathNode{op: "^", args: []*mathNode{node, s.parseUnary()}}
	}
	return node
}

func (s *mathState) parseLeftHand() *mathNode {
	node := s.parsePrimary()
	s.reject("!", "'")
	return node
}

func (s *mathState) parseAccessors(node *mathNode) *mathNode {
	s.reject("[", ".")
	if s.kind == tokenDelimiter && s.token == "(" && node.op == "symbol" {
		s.nesting++
		s.next()
		call := &mathNode{op: "call", name: node.name}
		if !(s.kind == tokenDelimiter && s.token == ")") {
			call.args = append(call.args, s.parseAssignment())
			for s.kind == tokenDelimiter && s.token == "," {
				s.next()
				call.args = append(call.args, s.parseAssignment())
			}
		}
		if !(s.kind == tokenDelimiter && s.token == ")") {
			mathFail("Parenthesis ) expected")
		}
		s.nesting--
		s.next()
		s.reject("[", ".")
		if s.kind == tokenDelimiter && s.token == "(" {
			unsupportedCase("chained call in a graph equation")
		}
		return call
	}
	return node
}

func (s *mathState) parsePrimary() *mathNode {
	if s.kind == tokenSymbol {
		name := s.token
		if mathReservedSymbols[name] {
			unsupportedCase("constant " + name + " in a graph equation")
		}
		if !scopeOnlySymbol.MatchString(name) {
			unsupportedCase("symbol " + name + " in a graph equation")
		}
		s.next()
		return s.parseAccessors(&mathNode{op: "symbol", name: name})
	}
	s.reject("\"", "'", "[", "{")
	if s.kind == tokenNumber {
		value, err := strconv.ParseFloat(s.token, 64)
		if err != nil {
			if numErr, ok := err.(*strconv.NumError); !ok || numErr.Err != strconv.ErrRange {
				unsupportedCase("number literal " + s.token)
			}
		}
		s.next()
		return &mathNode{op: "const", number: value}
	}
	if s.kind == tokenDelimiter && s.token == "(" {
		s.nesting++
		s.next()
		inner := s.parseAssignment()
		if !(s.kind == tokenDelimiter && s.token == ")") {
			mathFail("Parenthesis ) expected")
		}
		s.nesting--
		s.next()
		return s.parseAccessors(&mathNode{op: "paren", args: []*mathNode{inner}})
	}
	if s.token == "" {
		mathFail("Unexpected end of expression")
	}
	mathFail("Value expected")
	return nil
}

type mathValue struct {
	kind   int
	number float64
	flag   bool
}

const (
	mathNumber = iota
	mathBoolean
	mathComplex
	mathUndefined
	mathForeign
)

func mathNearlyEqual(x, y float64) bool {
	if x == y {
		return true
	}
	if math.IsNaN(x) || math.IsNaN(y) {
		return false
	}
	if !math.IsInf(x, 0) && !math.IsInf(y, 0) {
		diff := math.Abs(float64(x - y))
		if diff < 2.220446049250313e-16 {
			return true
		}
		return diff <= float64(math.Max(math.Abs(x), math.Abs(y))*1e-12)
	}
	return false
}

func mathRelation(name string, left, right mathValue) bool {
	if left.kind == mathComplex || right.kind == mathComplex {
		if name == "==" || name == "!=" {
			unsupportedCase("equality of complex values in a graph equation")
		}
		mathFail("No ordering relation is defined for complex numbers")
	}
	if left.kind != mathNumber || right.kind != mathNumber {
		unsupportedCase("comparison of non-numbers in a graph equation")
	}
	x, y := left.number, right.number
	switch name {
	case "<":
		return x < y && !mathNearlyEqual(x, y)
	case ">":
		return x > y && !mathNearlyEqual(x, y)
	case "<=":
		return x <= y || mathNearlyEqual(x, y)
	case ">=":
		return x >= y || mathNearlyEqual(x, y)
	case "==":
		return mathNearlyEqual(x, y)
	}
	return !mathNearlyEqual(x, y)
}

func mathIsInteger(value float64) bool {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return false
	}
	return value == math.Trunc(value)
}

func powFunction(x, y float64) float64 {
	if math.IsNaN(y) {
		return math.NaN()
	}
	if math.Abs(x) == 1 && math.IsInf(y, 0) {
		return math.NaN()
	}
	if y == 2 {
		return float64(x * x)
	}
	return math.Pow(x, y)
}

func mathPower(x, y float64) mathValue {
	if mathIsInteger(y) || x >= 0 {
		if (float64(x*x) < 1 && math.IsInf(y, 1)) || (float64(x*x) > 1 && math.IsInf(y, -1)) {
			return mathValue{kind: mathNumber, number: 0}
		}
		return mathValue{kind: mathNumber, number: powFunction(x, y)}
	}
	if (float64(x*x) < 1 && math.IsInf(y, 1)) || (float64(x*x) > 1 && math.IsInf(y, -1)) {
		return mathValue{kind: mathNumber, number: 0}
	}
	return mathValue{kind: mathComplex}
}

func (n *mathNode) eval(scope map[string]mathValue) mathValue {
	switch n.op {
	case "empty":
		return mathValue{kind: mathUndefined}
	case "const":
		return mathValue{kind: mathNumber, number: n.number}
	case "symbol":
		value, ok := scope[n.name]
		if !ok {
			mathFail("Undefined symbol " + n.name)
		}
		if value.kind == mathForeign {
			unsupportedCase("non-numeric region point coordinate")
		}
		return value
	case "paren":
		return n.args[0].eval(scope)
	case "assign":
		value := n.args[0].eval(scope)
		scope[n.name] = value
		return value
	case "call":
		mathFail("not a function")
	case "chain":
		values := make([]mathValue, len(n.args))
		for i, arg := range n.args {
			values[i] = arg.eval(scope)
		}
		for i, name := range n.chain {
			if !mathRelation(name, values[i], values[i+1]) {
				return mathValue{kind: mathBoolean, flag: false}
			}
		}
		return mathValue{kind: mathBoolean, flag: true}
	case "<", ">", "<=", ">=", "==", "!=":
		left := n.args[0].eval(scope)
		right := n.args[1].eval(scope)
		return mathValue{kind: mathBoolean, flag: mathRelation(n.op, left, right)}
	case "neg", "pos":
		value := n.args[0].eval(scope)
		if value.kind == mathComplex {
			return value
		}
		if value.kind != mathNumber {
			unsupportedCase("unary operator on a non-number in a graph equation")
		}
		if n.op == "neg" {
			value.number = -value.number
		}
		return value
	}
	left := n.args[0].eval(scope)
	right := n.args[1].eval(scope)
	if left.kind == mathComplex || right.kind == mathComplex {
		if left.kind == mathBoolean || right.kind == mathBoolean || left.kind == mathUndefined || right.kind == mathUndefined {
			unsupportedCase("mixed complex arithmetic in a graph equation")
		}
		return mathValue{kind: mathComplex}
	}
	if left.kind != mathNumber || right.kind != mathNumber {
		unsupportedCase("arithmetic on non-numbers in a graph equation")
	}
	x, y := left.number, right.number
	switch n.op {
	case "+":
		return mathValue{kind: mathNumber, number: float64(x + y)}
	case "-":
		return mathValue{kind: mathNumber, number: float64(x - y)}
	case "*":
		return mathValue{kind: mathNumber, number: float64(x * y)}
	case "/":
		return mathValue{kind: mathNumber, number: float64(x / y)}
	case "^":
		return mathPower(x, y)
	}
	unsupportedCase("operator " + n.op + " in a graph equation")
	return mathValue{}
}

func mathTruthy(expression string, x, y interface{}) (result bool, failed bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if _, ok := recovered.(*mathError); ok {
				result, failed = false, true
				return
			}
			panic(recovered)
		}
	}()
	state := &mathState{text: utf16Units(expression)}
	node := state.parseStart()
	scope := map[string]mathValue{}
	for name, raw := range map[string]interface{}{"x": x, "y": y} {
		if number, ok := raw.(float64); ok {
			scope[name] = mathValue{kind: mathNumber, number: number}
		} else {
			scope[name] = mathValue{kind: mathForeign}
		}
	}
	value := node.eval(scope)
	switch value.kind {
	case mathNumber:
		return value.number != 0 && !math.IsNaN(value.number), false
	case mathBoolean:
		return value.flag, false
	case mathComplex:
		return true, false
	}
	return false, false
}
