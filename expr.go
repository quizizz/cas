package cas

import (
	"math"
	"strconv"
	"strings"
	"sync/atomic"
)

const (
	compareIterations = 12
	compareTolerance  = 9
	maxSimplifyRounds = 5000
)

type Options struct {
	Once          bool
	PreciseFloats bool
	KeepNegative  bool
}

func (o *Options) preciseFloats() bool {
	return o != nil && o.PreciseFloats
}

type TexOptions struct {
	Display bool
	Dynamic bool
	Times   bool
}

func DefaultTexOptions() TexOptions {
	return TexOptions{Display: true, Dynamic: true, Times: false}
}

type Dialect int32

const (
	DialectDefault Dialect = iota
	DialectKAS
	DialectPerseusCustom
)

type ParseOptions struct {
	Functions        []string
	DecimalSeparator string
	Dialect          Dialect
}

type Vars map[string]interface{}

type UnitPower struct {
	Unit string
	Pow  float64
}

type VarsComparison struct {
	Equal             bool
	EqualIgnoringCase bool
}

type Expr interface {
	core() *node
	hints() *hints
	typeName() string
	argList() []Expr
	construct(args []Expr) Expr
	recurse(f func(Expr) Expr) Expr
	ownValues() []Expr
	exprArgs() []Expr

	evalJS(vars jsVars, opts *ParseOptions) jsValue
	compileJS() compiledExpr
	raiseToThe(exp Expr, opts *Options) Expr
	isSubtract() bool
	isDivide() bool
	isRoot() bool
	needsExplicitMul() bool
	asMul() Expr
	completeParse() Expr
	abs() Expr

	Eval(vars Vars, opts *ParseOptions) float64
	Compile() func(vars Vars) float64
	Codegen() string
	Print() string
	Tex() string
	AsTex(opts *TexOptions) string
	Repr() string
	Strip() Expr
	Normalize() Expr
	Expand() Expr
	Factor(opts *Options) Expr
	Collect(opts *Options) Expr
	Equals(other Expr) bool
	Simplify(opts *Options) Expr
	IsSimplified() bool
	GetVars(excludeFunc bool) []string
	GetConsts() []string
	GetUnits() []UnitPower
	SameVars(other Expr) VarsComparison
	Compare(other Expr) bool
	PartialEval(vars Vars) Expr
	SameForm(other Expr) bool
	FindGCD(factor Expr) Expr
	GetDenominator() Expr
	IsPositive() bool
	IsNegative() bool
	AsPositiveFactor() Expr
	Negate() Expr
}

type hints struct {
	parens   bool
	open     bool
	negate   bool
	subtract bool
	divide   bool
	root     bool
	fraction bool
	entered  bool
}

var defaultHints = &hints{}

func (h *hints) any() bool {
	return h.parens || h.open || h.negate || h.subtract || h.divide || h.root || h.fraction || h.entered
}

func (h *hints) clone() *hints {
	copied := *h
	return &copied
}

func (h *hints) set(name string) {
	switch name {
	case "parens":
		h.parens = true
	case "open":
		h.open = true
	case "negate":
		h.negate = true
	case "subtract":
		h.subtract = true
	case "divide":
		h.divide = true
	case "root":
		h.root = true
	case "fraction":
		h.fraction = true
	case "entered":
		h.entered = true
	}
}

type node struct {
	self     Expr
	ownHints *hints
}

func (n *node) core() *node {
	return n
}

func (n *node) hints() *hints {
	if n.ownHints != nil {
		return n.ownHints
	}
	return defaultHints
}

func addHint(e Expr, hint string) Expr {
	if hint == "" {
		return e
	}
	source := e.hints()
	expr := e.construct(e.argList())
	copied := source.clone()
	copied.set(hint)
	expr.core().ownHints = copied
	return expr
}

func mapArgs(args []Expr, f func(Expr) Expr) []Expr {
	mapped := make([]Expr, len(args))
	for i, arg := range args {
		pollTimeLimit()
		if isJunkString(arg) {
			mapped[i] = arg
		} else {
			mapped[i] = f(arg)
		}
	}
	return mapped
}

func (n *node) recurse(f func(Expr) Expr) Expr {
	return n.self.construct(mapArgs(n.self.argList(), f))
}

func (n *node) ownValues() []Expr {
	values := append([]Expr{}, n.self.argList()...)
	if n.ownHints != nil {
		values = append(values, junkObjectValue)
	}
	return values
}

func (n *node) exprArgs() []Expr {
	var children []Expr
	for _, arg := range n.self.argList() {
		if !isJunk(arg) {
			children = append(children, arg)
		}
	}
	return children
}

func (n *node) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	throwAbstract(n.self)
	return jsUndefined
}

func (n *node) Eval(vars Vars, opts *ParseOptions) float64 {
	return n.self.evalJS(toJSVars(vars), opts).toNumber()
}

func (n *node) Codegen() string {
	throwAbstract(n.self)
	return ""
}

func (n *node) AsTex(opts *TexOptions) string {
	options := DefaultTexOptions()
	if opts != nil {
		options = *opts
	}
	tex := n.self.Tex()
	if lacksOutput(n.self) && !options.Display && (options.Dynamic || options.Times) {
		throwTypeError("Cannot read properties of undefined (reading 'replace')")
	}
	if options.Display {
		tex = "\\displaystyle " + tex
	}
	if options.Dynamic {
		tex = strings.ReplaceAll(tex, "(", "\\left(")
		tex = strings.ReplaceAll(tex, ")", "\\right)")
	}
	if options.Times {
		tex = strings.ReplaceAll(tex, "\\cdot", "\\times")
	}
	return tex
}

func (n *node) Repr() string {
	args := n.self.argList()
	parts := make([]string, len(args))
	for i, arg := range args {
		if isJunkString(arg) {
			parts[i] = arg.(*junk).value.str
		} else {
			parts[i] = arg.Repr()
		}
	}
	return n.self.typeName() + "(" + strings.Join(parts, ",") + ")"
}

func (n *node) Strip() Expr {
	guardStack()
	return n.self.recurse(func(e Expr) Expr { return e.Strip() })
}

func (n *node) Normalize() Expr {
	guardStack()
	return n.self.recurse(func(e Expr) Expr { return e.Normalize() })
}

func (n *node) Expand() Expr {
	guardStack()
	return n.self.recurse(func(e Expr) Expr { return e.Expand() })
}

func (n *node) Factor(opts *Options) Expr {
	guardStack()
	return n.self.recurse(func(e Expr) Expr { return e.Factor(opts) })
}

func (n *node) Collect(opts *Options) Expr {
	guardStack()
	return n.self.recurse(func(e Expr) Expr { return e.Collect(opts) })
}

func (n *node) completeParse() Expr {
	return n.self.recurse(func(e Expr) Expr { return e.completeParse() })
}

func (n *node) Equals(other Expr) bool {
	return n.self.Normalize().Print() == other.Normalize().Print()
}

func (n *node) Simplify(opts *Options) Expr {
	options := &Options{}
	if opts != nil {
		copied := *opts
		options = &copied
	}
	current := n.self
	visited := map[string]bool{}
	for round := 0; ; round++ {
		if round > maxSimplifyRounds {
			throwRangeError("Maximum call stack size exceeded")
		}
		if !options.Once {
			key := structureKey(current)
			if visited[key] {
				throwRangeError("Maximum call stack size exceeded")
			}
			visited[key] = true
		}
		step1 := current.Factor(options)
		step2 := step1.Collect(options)
		if step1.Equals(step2) {
			step2 = current.Collect(options)
		}
		step3 := step2.Expand()
		step4 := step3.Collect(options)
		if step3.Equals(step4) {
			step4 = step2.Collect(options)
		}
		simplified := step4
		if options.Once || current.Equals(simplified) {
			return simplified
		}
		current = simplified
	}
}

func (n *node) IsSimplified() bool {
	return n.self.Equals(n.self.Simplify(nil))
}

func (n *node) GetVars(excludeFunc bool) []string {
	all := []string{}
	for _, child := range n.self.exprArgs() {
		all = append(all, child.GetVars(excludeFunc)...)
	}
	return sortJSStrings(uniqueStrings(all))
}

func (n *node) GetConsts() []string {
	all := []string{}
	for _, child := range n.self.exprArgs() {
		all = append(all, child.GetConsts()...)
	}
	return sortJSStrings(uniqueStrings(all))
}

func (n *node) GetUnits() []UnitPower {
	all := []UnitPower{}
	for _, child := range n.self.exprArgs() {
		all = append(all, child.GetUnits()...)
	}
	return all
}

func has(e Expr, predicate func(Expr) bool) bool {
	if predicate(e) {
		return true
	}
	for _, child := range e.exprArgs() {
		if has(child, predicate) {
			return true
		}
	}
	return false
}

func (n *node) raiseToThe(exp Expr, opts *Options) Expr {
	guardStack()
	return newPow(n.self, exp)
}

func (n *node) isSubtract() bool {
	return false
}

func (n *node) isDivide() bool {
	return false
}

func (n *node) isRoot() bool {
	return false
}

func (n *node) needsExplicitMul() bool {
	args := n.self.argList()
	if len(args) == 0 {
		throwTypeError("Cannot read properties of undefined (reading 'needsExplicitMul')")
	}
	return args[0].needsExplicitMul()
}

func (n *node) SameVars(other Expr) VarsComparison {
	vars1 := n.self.GetVars(false)
	vars2 := other.GetVars(false)
	lower := func(items []string) []string {
		lowered := make([]string, len(items))
		for i, item := range items {
			lowered[i] = strings.ToLower(item)
		}
		return sortJSStrings(uniqueStrings(lowered))
	}
	return VarsComparison{
		Equal:             len(differenceStrings(vars1, vars2)) == 0,
		EqualIgnoringCase: len(differenceStrings(lower(vars1), lower(vars2))) == 0,
	}
}

func compareDelta(num1, num2 float64) float64 {
	if math.Abs(num1) < 1 || math.Abs(num2) < 1 {
		return math.Abs(num1 - num2)
	}
	return math.Abs(1 - num1/num2)
}

func equalNumbers(value1, value2 jsValue) bool {
	delta := compareDelta(value1.toNumber(), value2.toNumber())
	if jsStrictEquals(value1, value2) {
		return true
	}
	isNaN := func(v jsValue) bool { return v.kind == jsNumberKind && math.IsNaN(v.num) }
	if isNaN(value1) && isNaN(value2) {
		return true
	}
	return delta < jsPow(10, -compareTolerance)
}

func unitListsEqual(a, b []UnitPower) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Unit != b[i].Unit {
			return false
		}
		x, y := a[i].Pow, b[i].Pow
		if math.IsNaN(x) || math.IsNaN(y) {
			if !(math.IsNaN(x) && math.IsNaN(y)) {
				return false
			}
			continue
		}
		if x != y {
			return false
		}
		if x == 0 && math.Signbit(x) != math.Signbit(y) {
			return false
		}
	}
	return true
}

var randomSource atomic.Pointer[func() float64]

func mathRandom() float64 {
	if source := randomSource.Load(); source != nil {
		return (*source)()
	}
	return defaultRandom()
}

func randomFloat(min, max float64) float64 {
	extent := max - min
	return float64(mathRandom()*extent) + min
}

func underscoreRandom(min, max float64) float64 {
	return min + math.Trunc(mathRandom()*(max-min+1))
}

func (n *node) Compare(other Expr) bool {
	self := n.self
	if isEq(other) {
		return false
	}
	varList := uniqueStrings(append(append([]string{}, self.GetVars(true)...), other.GetVars(true)...))

	if len(varList) == 0 && !has(self, isUnit) && !has(other, isUnit) {
		value1 := self.evalJS(nil, nil)
		value2 := other.evalJS(nil, nil)
		return equalNumbers(value1, value2)
	}

	expr1 := self.Collect(nil)
	expr2 := other.Collect(nil)

	unitList1 := self.GetUnits()
	unitList2 := other.GetUnits()
	if !unitListsEqual(unitList1, unitList2) {
		return false
	}

	for i := 0; i < compareIterations; i++ {
		pollTimeLimit()
		vars := jsVars{}
		valueRange := jsPow(10, float64(1+(3*i)/compareIterations))
		useFloats := i%2 == 0
		for _, name := range varList {
			if useFloats {
				vars[name] = jsNum(randomFloat(-valueRange, valueRange))
			} else {
				vars[name] = jsNum(underscoreRandom(-valueRange, valueRange))
			}
		}

		var equal bool
		if has(expr1, isFunc) || has(expr2, isFunc) || has(expr1, isUnit) || has(expr2, isUnit) {
			result1 := partialEval(expr1, vars)
			result2 := partialEval(expr2, vars)
			simplified1 := result1.Simplify(nil)
			simplified2 := result2.Simplify(nil)
			equal = simplified1.Equals(simplified2)
		} else {
			value1 := expr1.evalJS(vars, nil)
			value2 := expr2.evalJS(vars, nil)
			equal = equalNumbers(value1, value2)
		}
		if !equal {
			return false
		}
	}
	return true
}

func partialEval(e Expr, vars jsVars) Expr {
	if isUnit(e) {
		return e
	}
	if !has(e, isFunc) {
		return newFloatValue(jsStr(e.evalJS(vars, nil).toFixed(compareTolerance))).Collect(nil)
	}
	if function, ok := e.(*Func); ok {
		return newFunc(function.name, partialEval(function.arg, vars))
	}
	return e.recurse(func(child Expr) Expr { return partialEval(child, vars) })
}

func (n *node) PartialEval(vars Vars) Expr {
	return partialEval(n.self, toJSVars(vars))
}

func (n *node) SameForm(other Expr) bool {
	return n.self.Strip().Equals(other.Strip())
}

func (n *node) FindGCD(factor Expr) Expr {
	guardStack()
	if n.self.Equals(factor) {
		return factor
	}
	return numOne
}

func (n *node) GetDenominator() Expr {
	guardStack()
	return numOne
}

func (n *node) asMul() Expr {
	return newMul(numOne, n.self)
}

func (n *node) IsPositive() bool {
	guardStack()
	throwAbstract(n.self)
	return false
}

func (n *node) IsNegative() bool {
	guardStack()
	return false
}

func (n *node) AsPositiveFactor() Expr {
	guardStack()
	if n.self.IsPositive() {
		return n.self
	}
	return numOne
}

func (n *node) abs() Expr {
	throwAbstract(n.self)
	return nil
}

func (n *node) Negate() Expr {
	guardStack()
	return newMul(numNeg, n.self)
}

func isAdd(e Expr) bool {
	_, ok := e.(*Add)
	return ok
}

func isMul(e Expr) bool {
	_, ok := e.(*Mul)
	return ok
}

func isSeq(e Expr) bool {
	return isAdd(e) || isMul(e)
}

func isPow(e Expr) bool {
	_, ok := e.(*Pow)
	return ok
}

func isLog(e Expr) bool {
	_, ok := e.(*Log)
	return ok
}

func isTrig(e Expr) bool {
	_, ok := e.(*Trig)
	return ok
}

func isEq(e Expr) bool {
	_, ok := e.(*Eq)
	return ok
}

func isFunc(e Expr) bool {
	_, ok := e.(*Func)
	return ok
}

func isVar(e Expr) bool {
	_, ok := e.(*Var)
	return ok
}

func isUnit(e Expr) bool {
	_, ok := e.(*Unit)
	return ok
}

func isSymbol(e Expr) bool {
	switch e.(type) {
	case *Func, *Var, *Const, *Unit:
		return true
	}
	return false
}

func isInt(e Expr) bool {
	_, ok := e.(*Int)
	return ok
}

func isRational(e Expr) bool {
	switch e.(type) {
	case *Rational, *Int:
		return true
	}
	return false
}

func isNum(e Expr) bool {
	switch e.(type) {
	case *Rational, *Int, *Float:
		return true
	}
	return false
}

func seqTerms(e Expr) ([]Expr, bool) {
	switch seq := e.(type) {
	case *Add:
		return seq.terms, true
	case *Mul:
		return seq.terms, true
	}
	return nil, false
}

func structureKey(e Expr) string {
	var builder strings.Builder
	writeStructureKey(&builder, e)
	return builder.String()
}

func writeStructureKey(builder *strings.Builder, e Expr) {
	if e == nil {
		builder.WriteString("nil")
		return
	}
	if j, ok := e.(*junk); ok {
		builder.WriteString("junk<")
		builder.WriteString(strconv.Itoa(int(j.kind)))
		builder.WriteByte(':')
		builder.WriteString(strconv.Itoa(int(j.value.kind)))
		builder.WriteByte(':')
		builder.WriteString(strconv.FormatUint(math.Float64bits(j.value.num), 16))
		builder.WriteByte(':')
		builder.WriteString(strconv.Quote(j.value.str))
		builder.WriteByte('>')
		return
	}
	builder.WriteString(e.typeName())
	h := e.hints()
	flags := 0
	for index, flag := range []bool{h.parens, h.open, h.negate, h.subtract, h.divide, h.root, h.fraction, h.entered} {
		if flag {
			flags |= 1 << uint(index)
		}
	}
	builder.WriteByte('#')
	builder.WriteString(strconv.Itoa(flags))
	builder.WriteByte('(')
	for _, arg := range e.argList() {
		writeStructureKey(builder, arg)
		builder.WriteByte(',')
	}
	if sequence, ok := e.(seqExpr); ok && sequence.seqBase().objTerms {
		builder.WriteString("broken")
	}
	if trig, ok := e.(*Trig); ok {
		builder.WriteString("exp=")
		if trig.hasExpSlot {
			writeStructureKey(builder, trig.exp)
		} else {
			builder.WriteString("none")
		}
	}
	builder.WriteByte(')')
}
