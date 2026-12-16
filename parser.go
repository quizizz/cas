package cas

import (
	"sort"
	"strconv"
	"strings"
)

const (
	actionShift  = 1
	actionReduce = 2
	actionAccept = 3
)

type grammar struct {
	symbols        map[string]int
	terminals      map[int]string
	productions    [][2]int
	defaultActions map[int]int32
	table          [][]int32
}

type parseFailure struct {
	lexer    *lexer
	state    int
	token    string
	location lexerLocation
	line     int
}

type parserRun struct {
	grammar   *grammar
	lexer     *lexer
	yytext    string
	onFailure func(failure parseFailure)
	reduce    func(run *parserRun, production int, values []interface{}) (interface{}, bool)
}

func (g *grammar) expected(state int) []string {
	var ids []int
	for symbol, cell := range g.table[state] {
		if cell == 0 || symbol <= 2 {
			continue
		}
		if _, ok := g.terminals[symbol]; ok {
			ids = append(ids, symbol)
		}
	}
	sort.Ints(ids)
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = "'" + g.terminals[id] + "'"
	}
	return names
}

func (run *parserRun) parse() interface{} {
	g := run.grammar
	states := []int{0}
	values := []interface{}{nil}
	location := run.lexer.yylloc
	line := 0

	hasSymbol := false
	symbol := -1
	token := ""

	for {
		pollTimeLimit()
		state := states[len(states)-1]
		var action int32
		if defaultAction, ok := g.defaultActions[state]; ok {
			action = defaultAction
		} else {
			if !hasSymbol {
				token = run.lexer.lex()
				if id, ok := g.symbols[token]; ok && token != lexerEOF {
					symbol = id
				} else if token == lexerEOF {
					symbol = 1
				} else {
					symbol = -1
				}
				hasSymbol = true
			}
			if symbol >= 0 && symbol < len(g.table[state]) {
				action = g.table[state][symbol]
			}
		}

		kind := action >> 16
		argument := int(action & 0xffff)

		switch kind {
		case actionShift:
			states = append(states, argument)
			values = append(values, run.lexer.yytext)
			hasSymbol = false
			run.yytext = run.lexer.yytext
			line = run.lexer.yylineno
			location = run.lexer.yylloc
		case actionReduce:
			length := g.productions[argument][1]
			result, done := run.reduce(run, argument, values)
			if done {
				return result
			}
			states = states[:len(states)-length]
			values = values[:len(values)-length]
			values = append(values, result)
			next := g.table[states[len(states)-1]][g.productions[argument][0]]
			states = append(states, int(next&0xffff))
		case actionAccept:
			return true
		default:
			name := token
			if token == lexerEOF {
				name = "1"
			}
			if symbol >= 0 {
				if terminal, ok := g.terminals[symbol]; ok {
					name = terminal
				}
			}
			run.onFailure(parseFailure{lexer: run.lexer, state: state, token: name, location: location, line: line})
			return nil
		}
	}
}

var mathGrammar = &grammar{
	symbols:        mathParserSymbols,
	terminals:      mathParserTerminals,
	productions:    mathParserProductions,
	defaultActions: mathParserDefaultActions,
	table:          mathParserTable,
}

var customGrammar = &grammar{
	symbols:        customParserSymbols,
	terminals:      customParserTerminals,
	productions:    customParserProductions,
	defaultActions: customParserDefaultActions,
	table:          customParserTable,
}

var unitGrammar = &grammar{
	symbols:        unitParserSymbols,
	terminals:      unitParserTerminals,
	productions:    unitParserProductions,
	defaultActions: unitParserDefaultActions,
	table:          unitParserTable,
}

func stackExpr(value interface{}) Expr {
	if expr, ok := value.(Expr); ok {
		return expr
	}
	if text, ok := value.(string); ok {
		return junkString(text)
	}
	return junkUndefinedValue
}

func stackString(value interface{}) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

type trigPair struct {
	kind string
	exp  Expr
}

func mathReduce(run *parserRun, production int, values []interface{}) (interface{}, bool) {
	top := len(values) - 1
	at := func(offset int) interface{} { return values[top-offset] }

	switch production {
	case 1:
		return newEq(stackExpr(at(3)), stackString(at(2)), stackExpr(at(1))), true
	case 2:
		return at(1), true
	case 3:
		return newAddList([]Expr{}), true
	case 4, 7, 11, 13, 15, 20, 23, 25, 42, 43:
		return at(0), false
	case 5:
		return addCreateOrAppend(stackExpr(at(2)), stackExpr(at(0))), false
	case 6:
		return addCreateOrAppend(stackExpr(at(2)), handleNegative(stackExpr(at(0)), "subtract")), false
	case 8:
		return mulFold(mulCreateOrAppend(stackExpr(at(1)), stackExpr(at(0)))), false
	case 9:
		return mulFold(mulCreateOrAppend(stackExpr(at(2)), stackExpr(at(0)))), false
	case 10:
		return mulFold(handleDivide(stackExpr(at(2)), stackExpr(at(0)))), false
	case 12:
		return handleNegative(stackExpr(at(0)), ""), false
	case 14, 17:
		return trigPair{kind: run.yytext}, false
	case 16:
		pair := at(2).(trigPair)
		pair.exp = stackExpr(at(0))
		return pair, false
	case 18:
		return Expr(constE), false
	case 19:
		return numTen, false
	case 21:
		pair := at(1).(trigPair)
		return trigCreate(pair.kind, pair.exp, stackExpr(at(0))), false
	case 22:
		return logCreate(stackExpr(at(1)), stackExpr(at(0))), false
	case 24:
		return Expr(newPow(stackExpr(at(2)), stackExpr(at(0)))), false
	case 26, 34:
		return run.yytext, false
	case 27:
		return Expr(newVar(stackString(at(2)), stackExpr(at(0)))), false
	case 28:
		return Expr(newVar(stackString(at(0)), nil)), false
	case 29:
		return Expr(newConst(strings.ToLower(run.yytext))), false
	case 30:
		return intCreate(jsStringToNumber(run.yytext)), false
	case 31:
		return floatCreate(jsStringToNumber(run.yytext)), false
	case 32:
		return stackExpr(at(1)).completeParse(), false
	case 33:
		return addHint(stackExpr(at(1)).completeParse(), "parens"), false
	case 35, 36:
		return powSqrt(stackExpr(at(1))), false
	case 37:
		return powNthRoot(stackExpr(at(1)), stackExpr(at(4))), false
	case 38, 39, 40:
		return Expr(newAbs(stackExpr(at(1)))), false
	case 41:
		return Expr(newFunc(stackString(at(3)), stackExpr(at(1)))), false
	case 44:
		return handleDivide(stackExpr(at(4)), stackExpr(at(1))), false
	}
	return nil, false
}

func customReduce(run *parserRun, production int, values []interface{}) (interface{}, bool) {
	top := len(values) - 1
	at := func(offset int) interface{} { return values[top-offset] }

	switch production {
	case 1:
		return newEq(stackExpr(at(3)), stackString(at(2)), stackExpr(at(1))), true
	case 2:
		return at(1), true
	case 3:
		return newAddList([]Expr{}), true
	case 4, 8, 12, 15, 17, 22, 25, 27, 62, 63:
		return at(0), false
	case 5:
		return addCreateOrAppend(stackExpr(at(2)), stackExpr(at(0))), false
	case 6:
		return addCreateOrAppend(stackExpr(at(2)), handleNegative(stackExpr(at(0)), "subtract")), false
	case 7:
		return Expr(newFunc("plusminus", addCreateOrAppend(stackExpr(at(2)), stackExpr(at(0))))), false
	case 9:
		return mulFold(mulCreateOrAppend(stackExpr(at(1)), stackExpr(at(0)))), false
	case 10:
		return mulFold(mulCreateOrAppend(stackExpr(at(2)), stackExpr(at(0)))), false
	case 11:
		return mulFold(handleDivide(stackExpr(at(2)), stackExpr(at(0)))), false
	case 13:
		return handleNegative(stackExpr(at(0)), ""), false
	case 14:
		return Expr(newFunc("plusminus", stackExpr(at(0)))), false
	case 16, 19:
		return trigPair{kind: run.yytext}, false
	case 18:
		pair := at(2).(trigPair)
		pair.exp = stackExpr(at(0))
		return pair, false
	case 20:
		return Expr(constE), false
	case 21:
		return numTen, false
	case 23:
		pair := at(1).(trigPair)
		return trigCreate(pair.kind, pair.exp, stackExpr(at(0))), false
	case 24:
		return logCreate(stackExpr(at(1)), stackExpr(at(0))), false
	case 26:
		return Expr(newPow(stackExpr(at(2)), stackExpr(at(0)))), false
	case 28, 41, 42:
		return run.yytext, false
	case 29:
		return Expr(newVar(stackString(at(2)), stackExpr(at(0)))), false
	case 30:
		return Expr(newVar(stackString(at(0)), nil)), false
	case 31:
		return Expr(newConst(strings.ToLower(run.yytext))), false
	case 32:
		return intCreate(jsStringToNumber(run.yytext)), false
	case 33:
		return floatCreate(jsStringToNumber(run.yytext)), false
	case 34:
		return Expr(newVar("dx", nil)), false
	case 35:
		return Expr(newVar("dy", nil)), false
	case 36:
		return Expr(newVar(run.yytext, nil)), false
	case 37:
		return stackExpr(at(1)).completeParse(), false
	case 38:
		return Expr(newEq(stackExpr(at(3)), stackString(at(2)), stackExpr(at(1)))), false
	case 39:
		return Expr(newFunc("approaches", stackExpr(at(3)))), false
	case 40:
		return addHint(stackExpr(at(1)).completeParse(), "parens"), false
	case 43, 44:
		return powSqrt(stackExpr(at(1))), false
	case 45:
		return powNthRoot(stackExpr(at(1)), stackExpr(at(4))), false
	case 46, 47, 48:
		return Expr(newAbs(stackExpr(at(1)))), false
	case 49, 50, 52:
		return Expr(newFunc("int", stackExpr(at(1)))), false
	case 51:
		return Expr(newFunc("int", stackExpr(at(0)))), false
	case 53, 54:
		return Expr(newFunc("sum", stackExpr(at(1)))), false
	case 55:
		return Expr(newFunc("sum", stackExpr(at(0)))), false
	case 56, 57:
		return Expr(newFunc("lim", stackExpr(at(1)))), false
	case 58:
		return Expr(newFunc("lim", stackExpr(at(0)))), false
	case 59:
		return Expr(newFunc("d/dx", newVar("x", nil))), false
	case 60:
		return Expr(newFunc("d/dx", stackExpr(at(1)))), false
	case 61:
		return Expr(newFunc(stackString(at(3)), stackExpr(at(1)))), false
	case 64:
		return handleDivide(stackExpr(at(4)), stackExpr(at(1))), false
	}
	return nil, false
}

func withoutString(items []string, excluded string) []string {
	var kept []string
	for _, item := range items {
		if item != excluded {
			kept = append(kept, item)
		}
	}
	return kept
}

func runMathParser(input string, opts *ParseOptions) Expr {
	var functions []string
	if opts != nil && len(opts.Functions) > 0 {
		functions = withoutString(opts.Functions, "i")
	}

	if opts != nil && opts.DecimalSeparator != "" {
		input = strings.ReplaceAll(input, opts.DecimalSeparator, ".")
	}

	spec, selected, reduce := mathLexer(), mathGrammar, mathReduce
	if resolveDialect(opts) == DialectPerseusCustom {
		spec, selected, reduce = customLexer(), customGrammar, customReduce
	}

	lex := newLexer(spec, input)
	lex.symbolLexer = func(text string) string {
		if text == "e" {
			return "CONST"
		}
		if containsString(functions, text) {
			return "FUNC"
		}
		return "VAR"
	}
	lex.lexicalError = func(message string) {
		throwError(message)
	}

	run := &parserRun{
		grammar: selected,
		lexer:   lex,
		reduce:  reduce,
		onFailure: func(failure parseFailure) {
			throwError(strconv.Itoa(failure.location.firstColumn))
		},
	}
	result := run.parse()
	return stackExpr(result).completeParse()
}

func parseInternal(input string, opts *ParseOptions) (expr Expr, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			expr = nil
			err = recoveredError(recovered)
		}
	}()
	return runMathParser(input, opts), nil
}

func unitReduce(run *parserRun, production int, values []interface{}) (interface{}, bool) {
	top := len(values) - 1
	at := func(offset int) interface{} { return values[top-offset] }

	switch production {
	case 1:
		return &unitParseOutput{kind: "unitMagnitude", magnitude: stackString(at(2)), unit: at(1).(unitSpecs)}, true
	case 2:
		return &unitParseOutput{kind: "unitStandalone", unit: at(1).(unitSpecs)}, true
	case 3:
		return stackString(at(2)) + "e" + stackString(at(0)), false
	case 4, 13, 14, 15, 17:
		return at(0), false
	case 5:
		return unitSpecs{num: at(2).([]unitSpec), denom: at(0).([]unitSpec), hasDenom: true}, false
	case 6:
		return unitSpecs{num: at(0).([]unitSpec)}, false
	case 7:
		return append([]unitSpec{at(2).(unitSpec)}, at(0).([]unitSpec)...), false
	case 8:
		return append([]unitSpec{at(1).(unitSpec)}, at(0).([]unitSpec)...), false
	case 9:
		return []unitSpec{at(0).(unitSpec)}, false
	case 10:
		return unitSpec{name: stackString(at(2)), pow: jsStr(stackString(at(0)))}, false
	case 11:
		return unitSpec{name: stackString(at(0)), pow: jsNum(1)}, false
	case 12:
		return run.yytext, false
	case 16:
		return "-" + stackString(at(0)), false
	}
	return nil, false
}

func runUnitParser(input string) *unitParseOutput {
	lex := newLexer(unitLexer(), input)
	lex.symbolLexer = func(text string) string { return "ATOM" }
	lex.lexicalError = func(message string) {
		throwError(message)
	}

	run := &parserRun{
		grammar: unitGrammar,
		lexer:   lex,
		reduce:  unitReduce,
	}
	run.onFailure = func(failure parseFailure) {
		expected := unitGrammar.expected(failure.state)
		message := "Parse error on line " + strconv.Itoa(failure.line+1) + ":\n" +
			failure.lexer.showPosition() + "\nExpecting " + strings.Join(expected, ", ") +
			", got '" + failure.token + "'"
		throwError(message)
	}
	result := run.parse()
	output, ok := result.(*unitParseOutput)
	if !ok {
		throwTypeError("Cannot read properties of undefined (reading 'unit')")
	}
	return output
}
