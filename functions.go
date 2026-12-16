package cas

import "strings"

type Log struct {
	node
	base  Expr
	power Expr
}

func newLog(base, power Expr) *Log {
	logarithm := &Log{base: base, power: power}
	logarithm.self = logarithm
	return logarithm
}

func (l *Log) typeName() string {
	return "Log"
}

func (l *Log) argList() []Expr {
	return []Expr{l.base, l.power}
}

func (l *Log) construct(args []Expr) Expr {
	return newLog(args[0], args[1])
}

func (l *Log) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	power := l.power.evalJS(vars, opts).toNumber()
	base := l.base.evalJS(vars, opts).toNumber()
	return jsNum(jsLog(power) / jsLog(base))
}

func (l *Log) Codegen() string {
	return "(Math.log(" + l.power.Codegen() + ") / Math.log(" + l.base.Codegen() + "))"
}

func (l *Log) Print() string {
	power := "(" + l.power.Print() + ")"
	if l.isNatural() {
		return "ln" + power
	}
	return "log_(" + l.base.Print() + ") " + power
}

func (l *Log) Tex() string {
	power := "(" + l.power.Tex() + ")"
	if l.isNatural() {
		return "\\ln" + power
	}
	return "\\log_{" + l.base.Tex() + "}" + power
}

func (l *Log) Collect(opts *Options) Expr {
	guardStack()
	logarithm := l.self.recurse(func(e Expr) Expr { return e.Collect(opts) }).(*Log)

	if isNum(logarithm.power) && logarithm.power.evalJS(nil, nil).strictEqualsNumber(1) {
		return numZero
	}
	if logarithm.base.Equals(logarithm.power) {
		return numOne
	}
	if power, ok := logarithm.power.(*Pow); ok && power.base.Equals(logarithm.base) {
		return power.exp
	}
	return logarithm
}

func (l *Log) Expand() Expr {
	guardStack()
	logarithm := l.self.recurse(func(e Expr) Expr { return e.Expand() }).(*Log)

	if powerMul, ok := logarithm.power.(*Mul); ok {
		terms := make([]Expr, len(powerMul.terms))
		for i, term := range powerMul.terms {
			terms[i] = newLog(logarithm.base, term).Expand()
		}
		return newAddList(terms)
	}
	if power, ok := logarithm.power.(*Pow); ok {
		return newMul(power.exp, newLog(logarithm.base, power.base).Expand()).flatten()
	}
	if !logarithm.isNatural() {
		return handleDivide(newLog(constE, logarithm.power), newLog(constE, logarithm.base))
	}
	return logarithm
}

func (l *Log) IsPositive() bool {
	guardStack()
	logarithm, ok := l.self.Collect(nil).(*Log)
	if ok && isNum(logarithm.base) && isNum(logarithm.power) {
		return l.self.evalJS(nil, nil).toNumber() > 0
	}
	return false
}

func (l *Log) needsExplicitMul() bool {
	return false
}

func (l *Log) isNatural() bool {
	return l.base.Equals(constE)
}

func logCreate(base, power Expr) Expr {
	var logarithm Expr = newLog(base, power)
	if !power.hints().parens {
		logarithm = addHint(logarithm, "open")
	}
	return logarithm
}

type trigFunction struct {
	eval    func(arg float64) float64
	codegen func(arg string) string
	tex     string
	expand  func(t *Trig) Expr
}

func wrapCodegen(prefix string) func(string) string {
	return func(arg string) string {
		return prefix + arg + "))"
	}
}

func identityExpand(t *Trig) Expr {
	return t
}

var trigFunctions map[string]*trigFunction

func init() {
	trigFunctions = map[string]*trigFunction{
		"sin": {
			eval:    jsSin,
			codegen: wrapCodegen("Math.sin(("),
			tex:     "\\sin",
			expand:  identityExpand,
		},
		"cos": {
			eval:    jsCos,
			codegen: wrapCodegen("Math.cos(("),
			tex:     "\\cos",
			expand:  identityExpand,
		},
		"tan": {
			eval:    jsTan,
			codegen: wrapCodegen("Math.tan(("),
			tex:     "\\tan",
			expand: func(t *Trig) Expr {
				return handleDivide(newTrig("sin", t.arg), newTrig("cos", t.arg))
			},
		},
		"csc": {
			eval:    func(arg float64) float64 { return 1 / jsSin(arg) },
			codegen: wrapCodegen("(1/Math.sin("),
			tex:     "\\csc",
			expand: func(t *Trig) Expr {
				return handleDivide(numOne, newTrig("sin", t.arg))
			},
		},
		"sec": {
			eval:    func(arg float64) float64 { return 1 / jsCos(arg) },
			codegen: wrapCodegen("(1/Math.cos("),
			tex:     "\\sec",
			expand: func(t *Trig) Expr {
				return handleDivide(numOne, newTrig("cos", t.arg))
			},
		},
		"cot": {
			eval:    func(arg float64) float64 { return 1 / jsTan(arg) },
			codegen: wrapCodegen("(1/Math.tan("),
			tex:     "\\cot",
			expand: func(t *Trig) Expr {
				return handleDivide(newTrig("cos", t.arg), newTrig("sin", t.arg))
			},
		},
		"arcsin": {
			eval:    jsAsin,
			codegen: wrapCodegen("Math.asin(("),
			tex:     "\\arcsin",
		},
		"arccos": {
			eval:    jsAcos,
			codegen: wrapCodegen("Math.acos(("),
			tex:     "\\arccos",
		},
		"arctan": {
			eval:    jsAtan,
			codegen: wrapCodegen("Math.atan(("),
			tex:     "\\arctan",
		},
		"arccsc": {
			eval:    func(arg float64) float64 { return jsAsin(1 / arg) },
			codegen: wrapCodegen("Math.asin(1/("),
			tex:     "\\operatorname{arccsc}",
		},
		"arcsec": {
			eval:    func(arg float64) float64 { return jsAcos(1 / arg) },
			codegen: wrapCodegen("Math.acos(1/("),
			tex:     "\\operatorname{arcsec}",
		},
		"arccot": {
			eval:    func(arg float64) float64 { return jsAtan(1 / arg) },
			codegen: wrapCodegen("Math.atan(1/("),
			tex:     "\\operatorname{arccot}",
		},
		"sinh": {
			eval: func(arg float64) float64 {
				return (jsExp(arg) - jsExp(-arg)) / 2
			},
			codegen: func(arg string) string {
				return "((Math.exp(" + arg + ") - Math.exp(-(" + arg + "))) / 2)"
			},
			tex:    "\\sinh",
			expand: identityExpand,
		},
		"cosh": {
			eval: func(arg float64) float64 {
				return (jsExp(arg) + jsExp(-arg)) / 2
			},
			codegen: func(arg string) string {
				return "((Math.exp(" + arg + ") + Math.exp(-(" + arg + "))) / 2)"
			},
			tex:    "\\cosh",
			expand: identityExpand,
		},
		"tanh": {
			eval: func(arg float64) float64 {
				return (jsExp(arg) - jsExp(-arg)) / (jsExp(arg) + jsExp(-arg))
			},
			codegen: func(arg string) string {
				return "(" + "(Math.exp(" + arg + ") - Math.exp(-(" + arg + ")))" + " / " + "(Math.exp(" + arg + ") + Math.exp(-(" + arg + ")))" + ")"
			},
			tex: "\\tanh",
			expand: func(t *Trig) Expr {
				return handleDivide(newTrig("sinh", t.arg), newTrig("cosh", t.arg))
			},
		},
		"csch": {
			eval: func(arg float64) float64 { return 2 / (jsExp(arg) - jsExp(-arg)) },
			codegen: func(arg string) string {
				return "(2 / (Math.exp(" + arg + ") - Math.exp(-(" + arg + "))))"
			},
			tex: "\\csch",
			expand: func(t *Trig) Expr {
				return handleDivide(numOne, newTrig("sinh", t.arg))
			},
		},
		"sech": {
			eval: func(arg float64) float64 { return 2 / (jsExp(arg) + jsExp(-arg)) },
			codegen: func(arg string) string {
				return "(2 / (Math.exp(" + arg + ") + Math.exp(-(" + arg + "))))"
			},
			tex: "\\sech",
			expand: func(t *Trig) Expr {
				return handleDivide(numOne, newTrig("cosh", t.arg))
			},
		},
		"coth": {
			eval: func(arg float64) float64 {
				return (jsExp(arg) + jsExp(-arg)) / (jsExp(arg) - jsExp(-arg))
			},
			codegen: func(arg string) string {
				return "(" + "(Math.exp(" + arg + ") + Math.exp(-(" + arg + ")))" + " / " + "(Math.exp(" + arg + ") - Math.exp(-(" + arg + ")))" + ")"
			},
			tex: "\\coth",
			expand: func(t *Trig) Expr {
				return handleDivide(newTrig("cosh", t.arg), newTrig("sinh", t.arg))
			},
		},
	}
}

type Trig struct {
	node
	kind       string
	arg        Expr
	exp        Expr
	hasExpSlot bool
}

func newTrig(kind string, arg Expr) *Trig {
	trig := &Trig{kind: kind, arg: arg}
	trig.self = trig
	return trig
}

func (t *Trig) typeName() string {
	return "Trig"
}

func (t *Trig) argList() []Expr {
	return []Expr{junkString(t.kind), t.arg}
}

func (t *Trig) construct(args []Expr) Expr {
	return newTrig(junkToValue(args[0]).toString(), args[1])
}

func (t *Trig) ownValues() []Expr {
	values := []Expr{junkString(t.kind), t.arg}
	if t.ownHints != nil {
		values = append(values, junkObjectValue)
	}
	if t.hasExpSlot {
		if t.exp != nil {
			values = append(values, t.exp)
		} else {
			values = append(values, junkUndefinedValue)
		}
	}
	return values
}

func (t *Trig) function() *trigFunction {
	function, ok := trigFunctions[t.kind]
	if !ok {
		throwTypeError("Cannot read properties of undefined (reading '" + t.kind + "')")
	}
	return function
}

func (t *Trig) isEven() bool {
	return t.kind == "cos" || t.kind == "sec"
}

func (t *Trig) isInverse() bool {
	return strings.HasPrefix(t.kind, "arc")
}

func (t *Trig) isBasic() bool {
	return t.kind == "sin" || t.kind == "cos"
}

func (t *Trig) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	function := t.function().eval
	arg := t.arg.evalJS(vars, opts).toNumber()
	return jsNum(function(arg))
}

func (t *Trig) Codegen() string {
	function := t.function().codegen
	return function(t.arg.Codegen())
}

func (t *Trig) Print() string {
	return t.kind + "(" + t.arg.Print() + ")"
}

func (t *Trig) texSplit() (string, string) {
	function := t.function().tex
	arg := "(" + t.arg.Tex() + ")"
	return function, arg
}

func (t *Trig) Tex() string {
	function, arg := t.texSplit()
	return function + arg
}

func (t *Trig) IsPositive() bool {
	guardStack()
	trig, ok := t.self.Collect(nil).(*Trig)
	if ok && isNum(trig.arg) {
		return t.self.evalJS(nil, nil).toNumber() > 0
	}
	return false
}

func (t *Trig) completeParse() Expr {
	if t.exp != nil {
		pow := newPow(t, t.exp)
		t.exp = nil
		return pow
	}
	return t
}

func (t *Trig) needsExplicitMul() bool {
	return false
}

func (t *Trig) Expand() Expr {
	guardStack()
	trig := t.self.recurse(func(e Expr) Expr { return e.Expand() }).(*Trig)
	if !trig.isInverse() {
		expand := trig.function().expand
		return expand(trig)
	}
	return trig
}

func (t *Trig) Collect(opts *Options) Expr {
	guardStack()
	trig := t.self.recurse(func(e Expr) Expr { return e.Collect(opts) }).(*Trig)
	if !trig.isInverse() && trig.arg.IsNegative() {
		var arg Expr
		if isNum(trig.arg) {
			arg = trig.arg.abs()
		} else {
			arg = handleDivide(trig.arg, numNeg).Collect(opts)
		}

		if trig.isEven() {
			return newTrig(trig.kind, arg)
		}
		return newMul(numNeg, newTrig(trig.kind, arg))
	}
	return trig
}

func trigCreate(kind string, exp Expr, arg Expr) Expr {
	if exp != nil && exp.Equals(numNeg) {
		kind = "arc" + kind
		exp = nil
	}

	var result Expr = newTrig(kind, arg)
	if !arg.hints().parens {
		result = addHint(result, "open")
	}

	if exp != nil {
		trig := result.(*Trig)
		trig.exp = exp
		trig.hasExpSlot = true
	}

	return result
}

type Abs struct {
	node
	arg Expr
}

func newAbs(arg Expr) *Abs {
	abs := &Abs{arg: arg}
	abs.self = abs
	return abs
}

func (a *Abs) typeName() string {
	return "Abs"
}

func (a *Abs) argList() []Expr {
	return []Expr{a.arg}
}

func (a *Abs) construct(args []Expr) Expr {
	return newAbs(args[0])
}

func (a *Abs) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	return jsNum(jsAbs(a.arg.evalJS(vars, opts).toNumber()))
}

func (a *Abs) Codegen() string {
	return "Math.abs(" + a.arg.Codegen() + ")"
}

func (a *Abs) Print() string {
	return "abs(" + a.arg.Print() + ")"
}

func (a *Abs) Tex() string {
	return "\\left|" + a.arg.Tex() + "\\right|"
}

func (a *Abs) Collect(opts *Options) Expr {
	guardStack()
	abs := a.self.recurse(func(e Expr) Expr { return e.Collect(opts) }).(*Abs)

	if abs.arg.IsPositive() {
		return abs.arg
	}
	if isNum(abs.arg) {
		return abs.arg.abs()
	}
	if argMul, ok := abs.arg.(*Mul); ok {
		var positives, numbers, others []Expr
		for _, term := range argMul.terms {
			if term.IsPositive() {
				positives = append(positives, term)
			} else if isNum(term) {
				numbers = append(numbers, term)
			} else {
				others = append(others, term)
			}
		}

		if positives == nil {
			throwTypeError("Cannot read properties of undefined (reading 'concat')")
		}
		result := concatTerms(positives)
		for _, number := range numbers {
			result = append(result, number.abs())
		}

		if others == nil {
			throwTypeError("Cannot read properties of undefined (reading 'length')")
		}
		result = append(result, newAbs(newMulList(others).flatten()))

		return newMulList(result).flatten()
	}
	return abs
}

func (a *Abs) Expand() Expr {
	guardStack()
	abs := a.self.recurse(func(e Expr) Expr { return e.Expand() }).(*Abs)

	if argMul, ok := abs.arg.(*Mul); ok {
		terms := make([]Expr, len(argMul.terms))
		for i, term := range argMul.terms {
			terms[i] = newAbs(term)
		}
		return newMulList(terms)
	}
	return abs
}

func (a *Abs) IsPositive() bool {
	guardStack()
	return true
}
