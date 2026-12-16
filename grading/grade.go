package grading

import (
	"math"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/quizizz/cas"
)

const jsSpace = `[\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

var (
	trigPattern  = regexp.MustCompile(`(sin|cos|tan|cot|sec|csc|arcsin|arccos|arctan)` + jsSpace + `*\(*([-]?[0-9]+[,.]?[0-9]*([/][0-9]+[,.]?[0-9]*)*)\)*`)
	mixedPattern = regexp.MustCompile(`([0-9]+)(\\d?frac\{(?:[^{}]|\{[^{}]*\})*\}\{(?:[^{}]|\{[^{}]*\})*\})`)
	signPattern  = regexp.MustCompile(`≤|≥|>=|<=|<|>`)
)

var parseOptions = &cas.ParseOptions{Dialect: cas.DialectPerseusCustom}

type internalFailure struct {
	message string
}

type limitExceeded struct {
	message string
}

type session struct {
	errors    []string
	maxLength int
}

func (s *session) push(message string) {
	s.errors = append(s.errors, sliceUTF16(message, 200))
}

func (s *session) checkLength(text string) {
	if s.maxLength > 0 && len(text) > s.maxLength {
		panic(&limitExceeded{message: "input of " + strconv.Itoa(len(text)) + " bytes is longer than the limit of " + strconv.Itoa(s.maxLength)})
	}
}

func errorText(recovered interface{}) (string, bool) {
	switch typed := recovered.(type) {
	case *thrown:
		return typed.message, true
	case *cas.Error:
		if typed.Name == "InternalError" {
			panic(&internalFailure{message: typed.Message})
		}
		if typed.Name == cas.LimitErrorName {
			panic(&limitExceeded{message: typed.Message})
		}
		if typed.Message != "" {
			return typed.Message, true
		}
		if typed.Name != "" {
			return typed.Name, true
		}
		return "Error", true
	}
	return "", false
}

func attempt(action func()) (message string, failed bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			text, ok := errorText(recovered)
			if !ok {
				panic(recovered)
			}
			message, failed = text, true
		}
	}()
	action()
	return "", false
}

func requireString(value interface{}, name string) string {
	text, ok := value.(string)
	if ok {
		return text
	}
	if isNullish(value) {
		throw("Cannot read properties of " + describe(value) + " (reading 'replace')")
	}
	throw(name + ".replace is not a function")
	return ""
}

func degreeToRadian(text string) float64 {
	var value float64
	if strings.Contains(text, "/") {
		parts := strings.Split(text, "/")
		value = stringToNumber(parts[0])
		for _, part := range parts[1:] {
			value = float64(value / stringToNumber(part))
		}
	} else {
		value = stringToNumber(text)
	}
	return float64(value*math.Pi) / 180
}

func replaceAngleModeValues(input interface{}) string {
	text := requireString(input, "input")
	return trigPattern.ReplaceAllStringFunc(text, func(match string) string {
		groups := trigPattern.FindStringSubmatch(match)
		return groups[1] + numberToString(degreeToRadian(groups[2]))
	})
}

func rewriteMixedNumbers(input interface{}) string {
	text := requireString(input, "latex")
	return mixedPattern.ReplaceAllString(text, "(${1}+${2})")
}

func checkInput(tr *session, value interface{}) {
	if text, ok := value.(string); ok {
		tr.checkLength(text)
	}
}

func parseExpr(text string) cas.Expr {
	expr, err := cas.Parse(text, parseOptions)
	if err != nil {
		if cas.IsLimitError(err) {
			panic(err)
		}
		return nil
	}
	return expr
}

func (s *session) kasEqual(first, second string) bool {
	left := parseExpr(first)
	right := parseExpr(second)
	if left == nil {
		throw("Cannot read properties of undefined (reading 'sameVars')")
	}
	if right == nil {
		left.GetVars(false)
		throw("Cannot read properties of undefined (reading 'getVars')")
	}
	result, err := cas.Compare(left, right, nil)
	if err != nil {
		panic(err)
	}
	return result.Equal
}

func angleMode(meta interface{}) interface{} {
	return member(meta, "angleMode")
}

func evaluateEquationResponse(tr *session, responseValue, correctAnswer, matcher interface{}) bool {
	answered := lodashGet(responseValue, []string{"value"}, "")
	actual := lodashGet(correctAnswer, []string{"math", "latex", "0"}, "")
	isCorrect := false

	switch {
	case strictEquals(matcher, "equivalence"):
		message, failed := attempt(func() {
			checkInput(tr, answered)
			checkInput(tr, actual)
			answeredMeta := lodashGet(responseValue, []string{"meta"}, NewObject())
			actualMeta := lodashGet(correctAnswer, []string{"math", "meta"}, NewObject())
			if !isEmpty(answeredMeta) && !isEmpty(actualMeta) {
				answeredDegree := strictEquals(angleMode(answeredMeta), "degree")
				actualDegree := strictEquals(angleMode(actualMeta), "degree")
				switch {
				case answeredDegree && actualDegree:
					answered = replaceAngleModeValues(answered)
					actual = replaceAngleModeValues(actual)
				case answeredDegree:
					answered = replaceAngleModeValues(answered)
				case actualDegree:
					actual = replaceAngleModeValues(actual)
				}
			}
			answered = rewriteMixedNumbers(answered)
			actual = rewriteMixedNumbers(actual)
			isCorrect = tr.kasEqual(answered.(string), actual.(string))
		})
		if failed {
			tr.push(message)
		}
	case strictEquals(matcher, "exact"):
		isCorrect = strictEquals(answered, actual)
	}
	return isCorrect
}

type responseDetails struct {
	plots        interface{}
	regionPoints interface{}
}

func extractResponseData(responseAnswer interface{}) responseDetails {
	answered := prop(responseAnswer, "0")
	answerType := optional(answered, "type")
	if !truthy(answerType) {
		answerType = "PlotObject"
	}
	if strictEquals(answerType, "PlotObject") {
		return responseDetails{plots: prop(answered, "value"), regionPoints: []interface{}{}}
	}
	if strictEquals(answerType, "GraphicalObject") {
		first := prop(prop(answered, "value"), "0")
		plots := prop(first, "plots")
		region := prop(first, "inequalityRegionPoints")
		if !truthy(region) {
			region = []interface{}{}
		}
		return responseDetails{plots: plots, regionPoints: region}
	}
	throw("extractDetailsFromGraphResponse: Unhandled answerType")
	return responseDetails{}
}

func includesText(value interface{}, needle string, name string) interface{} {
	if isNullish(value) {
		return Undefined
	}
	text, ok := value.(string)
	if !ok {
		unsupportedCase(name + " is not a string")
	}
	return strings.Contains(text, needle)
}

func plotLineStyle(plot interface{}) interface{} {
	if style := optional(optional(plot, "config"), "lineStyle"); truthy(style) {
		return style
	}
	equation := prop(plot, "equation")
	if !truthy(includesText(equation, "=", "plot equation")) &&
		(truthy(includesText(equation, ">", "plot equation")) || truthy(includesText(equation, "<", "plot equation"))) {
		return "dashed"
	}
	return "solid"
}

func normalizeEquation(equation interface{}) string {
	return signPattern.ReplaceAllString(requireString(equation, "equationString"), "=")
}

func collectionValues(collection interface{}) []interface{} {
	switch typed := collection.(type) {
	case []interface{}:
		return typed
	case *Object:
		if typed.opaque {
			unsupportedCase("points of an unmodelled value")
		}
		var indexed []int
		var named []string
		for _, key := range typed.keys {
			if index, ok := arrayIndex(key); ok {
				indexed = append(indexed, index)
			} else {
				named = append(named, key)
			}
		}
		sort.Ints(indexed)
		values := make([]interface{}, 0, len(typed.keys))
		for _, index := range indexed {
			values = append(values, typed.values[strconv.Itoa(index)])
		}
		for _, key := range named {
			values = append(values, typed.values[key])
		}
		return values
	case string:
		if typed != "" {
			unsupportedCase("points given as a string")
		}
	}
	return nil
}

func orderingNumber(value interface{}) float64 {
	switch typed := value.(type) {
	case float64:
		return typed
	case nil:
		return 0
	case undefinedValue:
		return math.NaN()
	}
	unsupportedCase("point coordinate that is not a number")
	return 0
}

func compareAscending(value, other interface{}) int {
	left, right := orderingNumber(value), orderingNumber(other)
	if strictEquals(value, other) {
		return 0
	}
	_, valueUndefined := value.(undefinedValue)
	_, otherUndefined := other.(undefinedValue)
	valueNull, otherNull := value == nil, other == nil
	valueNumber, valueIsNumber := value.(float64)
	otherNumber, otherIsNumber := other.(float64)
	valueReflexive := !(valueIsNumber && math.IsNaN(valueNumber))
	otherReflexive := !(otherIsNumber && math.IsNaN(otherNumber))
	if (!otherNull && left > right) ||
		(valueNull && !otherUndefined && otherReflexive) ||
		(valueUndefined && otherReflexive) ||
		!valueReflexive {
		return 1
	}
	if (!valueNull && left < right) ||
		(otherNull && !valueUndefined && valueReflexive) ||
		(otherUndefined && valueReflexive) ||
		!otherReflexive {
		return -1
	}
	return 0
}

func sortPoints(collection interface{}) []interface{} {
	values := collectionValues(collection)
	type entry struct {
		value interface{}
		x, y  interface{}
		index int
	}
	entries := make([]entry, len(values))
	for i, value := range values {
		entries[i] = entry{
			value: value,
			x:     lodashGet(value, []string{"loc", "x"}, Undefined),
			y:     lodashGet(value, []string{"loc", "y"}, Undefined),
			index: i,
		}
	}
	sort.SliceStable(entries, func(a, b int) bool {
		if order := compareAscending(entries[a].x, entries[b].x); order != 0 {
			return order < 0
		}
		if order := compareAscending(entries[a].y, entries[b].y); order != 0 {
			return order < 0
		}
		return entries[a].index < entries[b].index
	})
	sorted := make([]interface{}, len(entries))
	for i, item := range entries {
		sorted[i] = item.value
	}
	return sorted
}

func farApart(x1, y1, x2, y2 float64) bool {
	dx := float64(x1 - x2)
	dy := float64(y1 - y2)
	distance := math.Sqrt(float64(dx*dx) + float64(dy*dy))
	if math.IsNaN(distance) {
		return false
	}
	if math.IsInf(distance, 1) || distance >= 1e21 {
		return true
	}
	scaled := new(big.Float).SetPrec(200).SetFloat64(distance)
	scaled.Mul(scaled, big.NewFloat(1000))
	scaled.Add(scaled, big.NewFloat(0.5))
	rounded, _ := scaled.Int(nil)
	return rounded.Cmp(big.NewInt(100)) > 0
}

func comparePlots(tr *session, plotA, plotB interface{}) bool {
	typeA := prop(plotA, "type")
	typeB := prop(plotB, "type")
	if !strictEquals(typeA, typeB) {
		return false
	}
	switch {
	case strictEquals(typeA, "Points"):
		pointsA := sortPoints(prop(prop(plotA, "data"), "points"))
		pointsB := sortPoints(prop(prop(plotB, "data"), "points"))
		if len(pointsA) != len(pointsB) {
			return false
		}
		for i := range pointsA {
			x1 := prop(prop(pointsA[i], "loc"), "x")
			y1 := prop(prop(pointsA[i], "loc"), "y")
			x2 := prop(prop(pointsB[i], "loc"), "x")
			y2 := prop(prop(pointsB[i], "loc"), "y")
			if farApart(toNumber(x1), toNumber(y1), toNumber(x2), toNumber(y2)) {
				return false
			}
		}
		return true
	case strictEquals(typeA, "Exponential"), strictEquals(typeA, "Quadratic"), strictEquals(typeA, "Linear"):
		if !strictEquals(plotLineStyle(plotA), plotLineStyle(plotB)) {
			return false
		}
		equationA := normalizeEquation(prop(plotA, "equation"))
		equationB := normalizeEquation(prop(plotB, "equation"))
		tr.checkLength(equationA)
		tr.checkLength(equationB)
		equal := false
		message, failed := attempt(func() {
			equal = tr.kasEqual(equationA, equationB)
		})
		if failed {
			tr.push(message)
			return false
		}
		return equal
	}
	tr.push("Unknown plot type " + templateString(typeA))
	return false
}

func templateString(value interface{}) string {
	switch typed := value.(type) {
	case nil:
		return "null"
	case undefinedValue:
		return "undefined"
	case bool:
		if typed {
			return "true"
		}
		return "false"
	case float64:
		return numberToString(typed)
	case string:
		return typed
	}
	unsupportedCase("plot type that is not a primitive")
	return ""
}

func listLength(value interface{}, name string) []interface{} {
	if isNullish(value) {
		throw("Cannot read properties of " + describe(value) + " (reading 'length')")
	}
	list, ok := value.([]interface{})
	if !ok {
		unsupportedCase(name + " is not an array")
	}
	return list
}

func doAllPlotsMatch(tr *session, responsePlots interface{}, answerPlots []interface{}) bool {
	plots := listLength(responsePlots, "response plots")
	if len(plots) != len(answerPlots) {
		return false
	}
	matched := map[int]bool{}
	for _, responsePlot := range plots {
		found := false
		for index, answerPlot := range answerPlots {
			cas.CheckTimeLimit()
			if !matched[index] && comparePlots(tr, responsePlot, answerPlot) {
				found = true
				matched[index] = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func checkInequalityRegion(tr *session, regionPoints interface{}, answerPlots []interface{}) bool {
	points, ok := regionPoints.([]interface{})
	if !ok {
		unsupportedCase("inequality region points are not an array")
	}
	if len(points) == 0 {
		return false
	}
	inequalities := make([]interface{}, len(answerPlots))
	for i, plot := range answerPlots {
		inequalities[i] = prop(plot, "equation")
	}
	for _, point := range points {
		for _, inequality := range inequalities {
			cas.CheckTimeLimit()
			holds := false
			_, failed := attempt(func() {
				text := requireString(inequality, "equationString")
				text = strings.ReplaceAll(strings.ReplaceAll(text, "≤", "<="), "≥", ">=")
				tr.checkLength(text)
				x := prop(prop(point, "loc"), "x")
				y := prop(prop(point, "loc"), "y")
				value, mathFailed := mathTruthy(text, x, y)
				if mathFailed {
					throw("mathjs error")
				}
				holds = value
			})
			if failed || !holds {
				return false
			}
		}
	}
	return true
}

func evaluateGraphingQuestion(tr *session, responseAnswer, answer, structure interface{}) bool {
	details := extractResponseData(responseAnswer)
	var answerPlots []interface{}
	if graphs := optional(structure, "graphs"); truthy(graphs) {
		list, ok := graphs.([]interface{})
		if !ok {
			unsupportedCase("graphs is not an array")
		}
		for _, graph := range list {
			plotID := prop(graph, "plotId")
			included := false
			switch typed := answer.(type) {
			case []interface{}:
				for _, item := range typed {
					if sameValueZero(item, plotID) {
						included = true
						break
					}
				}
			default:
				unsupportedCase("question answer is not an array")
			}
			if included {
				answerPlots = append(answerPlots, graph)
			}
		}
	}
	if !doAllPlotsMatch(tr, details.plots, answerPlots) {
		return false
	}
	if truthy(optional(optional(prop(structure, "settings"), "graphData"), "hasInequality")) {
		return checkInequalityRegion(tr, details.regionPoints, answerPlots)
	}
	return true
}
