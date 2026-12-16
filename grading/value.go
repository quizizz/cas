package grading

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
)

type undefinedValue struct{}

var Undefined interface{} = undefinedValue{}

type Object struct {
	keys   []string
	values map[string]interface{}
	opaque bool
}

func NewObject() *Object {
	return &Object{values: map[string]interface{}{}}
}

func NewOpaque() *Object {
	return &Object{values: map[string]interface{}{}, opaque: true}
}

func (o *Object) Set(key string, value interface{}) *Object {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
	return o
}

func (o *Object) Get(key string) (interface{}, bool) {
	value, ok := o.values[key]
	return value, ok
}

func (o *Object) Keys() []string {
	return append([]string(nil), o.keys...)
}

type thrown struct {
	message string
}

type unsupported struct {
	reason string
}

func throw(message string) {
	panic(&thrown{message: message})
}

func unsupportedCase(reason string) {
	panic(&unsupported{reason: reason})
}

func describe(value interface{}) string {
	switch value.(type) {
	case nil:
		return "null"
	case undefinedValue:
		return "undefined"
	}
	return "object"
}

func isNullish(value interface{}) bool {
	if value == nil {
		return true
	}
	_, ok := value.(undefinedValue)
	return ok
}

func arrayIndex(key string) (int, bool) {
	if key == "" || (len(key) > 1 && key[0] == '0') {
		return 0, false
	}
	index, err := strconv.Atoi(key)
	if err != nil || index < 0 {
		return 0, false
	}
	return index, true
}

func utf16Len(text string) int {
	return len(utf16.Encode([]rune(text)))
}

func member(value interface{}, key string) interface{} {
	switch typed := value.(type) {
	case *Object:
		if typed.opaque {
			unsupportedCase("property " + key + " of an unmodelled value")
		}
		if found, ok := typed.values[key]; ok {
			return found
		}
		return Undefined
	case []interface{}:
		if key == "length" {
			return float64(len(typed))
		}
		if index, ok := arrayIndex(key); ok && index < len(typed) {
			return typed[index]
		}
		return Undefined
	case string:
		if key == "length" {
			return float64(utf16Len(typed))
		}
		if _, ok := arrayIndex(key); ok {
			unsupportedCase("index into a string")
		}
		return Undefined
	}
	return Undefined
}

func prop(value interface{}, key string) interface{} {
	if isNullish(value) {
		throw("Cannot read properties of " + describe(value) + " (reading '" + key + "')")
	}
	return member(value, key)
}

func optional(value interface{}, key string) interface{} {
	if isNullish(value) {
		return Undefined
	}
	return member(value, key)
}

func lodashGet(value interface{}, path []string, fallback interface{}) interface{} {
	current := value
	for _, key := range path {
		if isNullish(current) {
			return fallback
		}
		current = member(current, key)
	}
	if _, ok := current.(undefinedValue); ok {
		return fallback
	}
	return current
}

func truthy(value interface{}) bool {
	switch typed := value.(type) {
	case nil:
		return false
	case undefinedValue:
		return false
	case bool:
		return typed
	case float64:
		return typed != 0 && !math.IsNaN(typed)
	case string:
		return typed != ""
	}
	return true
}

func strictEquals(a, b interface{}) bool {
	switch left := a.(type) {
	case nil:
		return b == nil
	case undefinedValue:
		_, ok := b.(undefinedValue)
		return ok
	case bool:
		right, ok := b.(bool)
		return ok && left == right
	case float64:
		right, ok := b.(float64)
		return ok && left == right
	case string:
		right, ok := b.(string)
		return ok && left == right
	case *Object:
		right, ok := b.(*Object)
		return ok && left == right
	case []interface{}:
		right, ok := b.([]interface{})
		return ok && len(left) > 0 && len(right) > 0 && &left[0] == &right[0]
	}
	return false
}

func sameValueZero(a, b interface{}) bool {
	left, leftOK := a.(float64)
	right, rightOK := b.(float64)
	if leftOK && rightOK && math.IsNaN(left) && math.IsNaN(right) {
		return true
	}
	return strictEquals(a, b)
}

func isEmpty(value interface{}) bool {
	switch typed := value.(type) {
	case string:
		return typed == ""
	case []interface{}:
		return len(typed) == 0
	case *Object:
		if typed.opaque {
			unsupportedCase("isEmpty of an unmodelled value")
		}
		return len(typed.keys) == 0
	}
	return true
}

func stringToNumber(text string) float64 {
	trimmed := strings.TrimFunc(text, func(r rune) bool {
		switch r {
		case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
			return true
		}
		return r >= 0x2000 && r <= 0x200a
	})
	if trimmed == "" {
		return 0
	}
	switch trimmed {
	case "Infinity", "+Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}
	for _, r := range trimmed {
		if !(r >= '0' && r <= '9') && r != '.' && r != '-' && r != '+' && r != 'e' && r != 'E' {
			if len(trimmed) > 2 && trimmed[0] == '0' && strings.ContainsRune("xXoObB", rune(trimmed[1])) {
				unsupportedCase("radix literal converted to a number")
			}
			return math.NaN()
		}
	}
	if trimmed == "." || trimmed == "+" || trimmed == "-" || strings.HasPrefix(trimmed, "e") || strings.HasPrefix(trimmed, "E") {
		return math.NaN()
	}
	parsed, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
			return parsed
		}
		return math.NaN()
	}
	return parsed
}

func toNumber(value interface{}) float64 {
	switch typed := value.(type) {
	case nil:
		return 0
	case undefinedValue:
		return math.NaN()
	case bool:
		if typed {
			return 1
		}
		return 0
	case float64:
		return typed
	case string:
		return stringToNumber(typed)
	}
	unsupportedCase("object converted to a number")
	return 0
}

func numberToString(value float64) string {
	switch {
	case math.IsNaN(value):
		return "NaN"
	case value == 0:
		return "0"
	case math.IsInf(value, 1):
		return "Infinity"
	case math.IsInf(value, -1):
		return "-Infinity"
	}
	if value < 0 {
		return "-" + numberToString(-value)
	}
	formatted := strconv.FormatFloat(value, 'e', -1, 64)
	mantissa, exponentText, _ := strings.Cut(formatted, "e")
	exponent, _ := strconv.Atoi(exponentText)
	digits := strings.Replace(mantissa, ".", "", 1)
	count := len(digits)
	point := exponent + 1
	switch {
	case count <= point && point <= 21:
		return digits + strings.Repeat("0", point-count)
	case 0 < point && point <= 21:
		return digits[:point] + "." + digits[point:]
	case -6 < point && point <= 0:
		return "0." + strings.Repeat("0", -point) + digits
	}
	sign := "+"
	if point-1 < 0 {
		sign = "-"
	}
	magnitude := point - 1
	if magnitude < 0 {
		magnitude = -magnitude
	}
	if count == 1 {
		return digits + "e" + sign + strconv.Itoa(magnitude)
	}
	return digits[:1] + "." + digits[1:] + "e" + sign + strconv.Itoa(magnitude)
}

func sliceUTF16(text string, limit int) string {
	units := utf16.Encode([]rune(text))
	if len(units) <= limit {
		return text
	}
	return string(utf16.Decode(units[:limit]))
}
