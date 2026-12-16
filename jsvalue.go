package cas

import (
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
)

type jsKind uint8

const (
	jsNumberKind jsKind = iota
	jsStringKind
	jsUndefinedKind
	jsObjectKind
)

type jsValue struct {
	kind jsKind
	num  float64
	str  string
}

var jsUndefined = jsValue{kind: jsUndefinedKind}
var jsObject = jsValue{kind: jsObjectKind}

func jsNum(f float64) jsValue {
	return jsValue{kind: jsNumberKind, num: f}
}

func jsStr(s string) jsValue {
	return jsValue{kind: jsStringKind, str: s}
}

func (v jsValue) toNumber() float64 {
	switch v.kind {
	case jsNumberKind:
		return v.num
	case jsStringKind:
		return jsStringToNumber(v.str)
	}
	return math.NaN()
}

func (v jsValue) toString() string {
	switch v.kind {
	case jsNumberKind:
		return jsNumberToString(v.num)
	case jsStringKind:
		return v.str
	case jsUndefinedKind:
		return "undefined"
	}
	return "[object Object]"
}

func (v jsValue) propertyToString() string {
	if v.kind == jsUndefinedKind {
		throwTypeError("Cannot read properties of undefined (reading 'toString')")
	}
	return v.toString()
}

func jsAdd(a, b jsValue) jsValue {
	if a.kind == jsStringKind || b.kind == jsStringKind || a.kind == jsObjectKind || b.kind == jsObjectKind {
		return jsStr(a.toString() + b.toString())
	}
	return jsNum(a.toNumber() + b.toNumber())
}

func (v jsValue) strictEqualsNumber(f float64) bool {
	return v.kind == jsNumberKind && v.num == f
}

func jsStrictEquals(a, b jsValue) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case jsNumberKind:
		return a.num == b.num
	case jsStringKind:
		return a.str == b.str
	case jsUndefinedKind:
		return true
	}
	return false
}

func jsLessThan(a, b jsValue) bool {
	if a.kind == jsStringKind && b.kind == jsStringKind {
		return jsStringLess(a.str, b.str)
	}
	return a.toNumber() < b.toNumber()
}

func (v jsValue) toFixed(digits int) string {
	if v.kind != jsNumberKind {
		throwTypeError("toFixed is not a function")
	}
	return jsToFixed(v.num, digits)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func jsStringLess(a, b string) bool {
	if isASCII(a) && isASCII(b) {
		return a < b
	}
	ua := utf16.Encode([]rune(a))
	ub := utf16.Encode([]rune(b))
	for i := 0; i < len(ua) && i < len(ub); i++ {
		if ua[i] != ub[i] {
			return ua[i] < ub[i]
		}
	}
	return len(ua) < len(ub)
}

func utf16Length(s string) int {
	if isASCII(s) {
		return len(s)
	}
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func jsNumberToString(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	if f == 0 {
		return "0"
	}
	if math.IsInf(f, 1) {
		return "Infinity"
	}
	if math.IsInf(f, -1) {
		return "-Infinity"
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return strconv.FormatInt(int64(f), 10)
	}
	sign := ""
	if f < 0 {
		sign = "-"
		f = -f
	}
	formatted := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, exponentText, _ := strings.Cut(formatted, "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	exponent, _ := strconv.Atoi(exponentText)
	n := exponent + 1
	k := len(digits)
	switch {
	case k <= n && n <= 21:
		return sign + digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return sign + digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return sign + "0." + strings.Repeat("0", -n) + digits
	}
	e := n - 1
	expSign := "+"
	if e < 0 {
		expSign = "-"
		e = -e
	}
	if k == 1 {
		return sign + digits + "e" + expSign + strconv.Itoa(e)
	}
	return sign + digits[:1] + "." + digits[1:] + "e" + expSign + strconv.Itoa(e)
}

func jsToFixed(x float64, digits int) string {
	if digits < 0 || digits > 100 {
		panic(&Error{Name: "RangeError", Message: "toFixed() digits argument must be between 0 and 100"})
	}
	if math.IsNaN(x) {
		return "NaN"
	}
	if math.IsInf(x, 0) || math.Abs(x) >= 1e21 {
		return jsNumberToString(x)
	}
	sign := ""
	if x < 0 {
		sign = "-"
		x = -x
	}
	exact := strconv.FormatFloat(x, 'f', 1100, 64)
	integerPart, fractionPart, _ := strings.Cut(exact, ".")
	kept := []byte(integerPart + fractionPart[:digits])
	if fractionPart[digits] >= '5' {
		i := len(kept) - 1
		for i >= 0 {
			if kept[i] == '9' {
				kept[i] = '0'
				i--
				continue
			}
			kept[i]++
			break
		}
		if i < 0 {
			kept = append([]byte{'1'}, kept...)
		}
	}
	split := len(kept) - digits
	if digits == 0 {
		return sign + string(kept)
	}
	return sign + string(kept[:split]) + "." + string(kept[split:])
}

func jsIsWhitespace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

var jsDecimalLiteral = regexp.MustCompile(`^[+-]?(?:[0-9]+\.?[0-9]*(?:[eE][+-]?[0-9]+)?|\.[0-9]+(?:[eE][+-]?[0-9]+)?)$`)

func jsStringToNumber(s string) float64 {
	s = strings.TrimFunc(s, jsIsWhitespace)
	if s == "" {
		return 0
	}
	switch s {
	case "Infinity", "+Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}
	if len(s) > 2 && s[0] == '0' {
		base := 0
		switch s[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 0 {
			digits := s[2:]
			if digits == "" || strings.ContainsAny(digits, "+-_") {
				return math.NaN()
			}
			exact, ok := new(big.Int).SetString(digits, base)
			if !ok {
				return math.NaN()
			}
			value, _ := new(big.Float).SetInt(exact).Float64()
			return value
		}
	}
	if !jsDecimalLiteral.MatchString(s) {
		return math.NaN()
	}
	value, _ := strconv.ParseFloat(s, 64)
	return value
}

var decimalPlacesPattern = regexp.MustCompile(`(?:\.([0-9]+))?(?:[eE]([+-]?[0-9]+))?$`)

func jsDecimalPlaces(text string) float64 {
	match := decimalPlacesPattern.FindStringSubmatch(text)
	if match == nil {
		return 0
	}
	fractionDigits := float64(len(match[1]))
	exponent := 0.0
	if match[2] != "" {
		exponent = jsStringToNumber(match[2])
	}
	return math.Max(0, fractionDigits-exponent)
}

func jsIsArrayIndex(key string) bool {
	if key == "" || len(key) > 10 {
		return false
	}
	if key == "0" {
		return true
	}
	if key[0] < '1' || key[0] > '9' {
		return false
	}
	for i := 1; i < len(key); i++ {
		if key[i] < '0' || key[i] > '9' {
			return false
		}
	}
	value, err := strconv.ParseUint(key, 10, 64)
	return err == nil && value <= 4294967294
}
