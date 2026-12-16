package cas

import (
	"math"
	"strings"
)

type numExpr interface {
	Expr
	nValue() jsValue
	dValue() jsValue
	add(other Expr, opts *Options) Expr
	mul(other Expr, opts *Options) Expr
	isSimple() bool
	getDecimalPlaces() float64
	asRational() Expr
}

func asNumExpr(e Expr) numExpr {
	number, ok := e.(numExpr)
	if !ok {
		if isJunkUndefined(e) {
			throwTypeError("Cannot read properties of undefined")
		}
		throwTypeError("value is not a number node")
	}
	return number
}

func numberN(e Expr) jsValue {
	return propertyN(e)
}

func numberD(e Expr) jsValue {
	return propertyD(e)
}

func propertyN(e Expr) jsValue {
	if number, ok := e.(numExpr); ok {
		return number.nValue()
	}
	if isJunkUndefined(e) {
		throwTypeError("Cannot read properties of undefined (reading 'n')")
	}
	return jsUndefined
}

func propertyD(e Expr) jsValue {
	if number, ok := e.(numExpr); ok {
		return number.dValue()
	}
	if isJunkUndefined(e) {
		throwTypeError("Cannot read properties of undefined (reading 'd')")
	}
	return jsUndefined
}

type num struct {
	node
}

func (n *num) number() numExpr {
	return n.self.(numExpr)
}

func (n *num) Repr() string {
	return n.self.Print()
}

func (n *num) Strip() Expr {
	return n.self.abs()
}

func (n *num) recurse(f func(Expr) Expr) Expr {
	return n.self
}

func (n *num) Codegen() string {
	return n.self.Print()
}

func (n *num) isSubtract() bool {
	return n.hints().subtract
}

func (n *num) needsExplicitMul() bool {
	return true
}

func (n *num) IsPositive() bool {
	return n.self.evalJS(nil, nil).toNumber() > 0
}

func (n *num) IsNegative() bool {
	return n.self.evalJS(nil, nil).toNumber() < 0
}

func (n *num) AsPositiveFactor() Expr {
	if n.self.IsPositive() {
		return n.self
	}
	return n.self.abs()
}

func (n *num) getDecimalPlaces() float64 {
	return jsDecimalPlaces(n.number().nValue().toString())
}

func numFindGCD(a, b float64) float64 {
	pollTimeLimit()
	a = math.Abs(a)
	b = math.Abs(b)

	if a != math.Floor(a) || b != math.Floor(b) {
		return 1
	}

	for b != 0 && !math.IsNaN(b) {
		mod := math.Mod(a, b)
		a = b
		b = mod
	}

	return a
}

func negativeOne(hint string) Expr {
	switch hint {
	case "subtract":
		return numSub
	case "divide":
		return numDiv
	}
	return numNeg
}

func numMin(numbers ...Expr) Expr {
	computed := jsNum(math.Inf(1))
	var value Expr = junkOf(jsNum(math.Inf(1)))
	for _, number := range numbers {
		candidate := number.evalJS(nil, nil)
		if jsLessThan(candidate, computed) {
			value = number
			computed = candidate
		}
	}
	return value
}

type Rational struct {
	num
	n jsValue
	d jsValue
}

func newRationalValue(numerator, denominator jsValue) *Rational {
	n, d := numerator, denominator
	if d.toNumber() < 0 {
		n = jsNum(-n.toNumber())
		d = jsNum(-d.toNumber())
	}
	rational := &Rational{n: n, d: d}
	rational.self = rational
	return rational
}

func newRational(numerator, denominator float64) *Rational {
	return newRationalValue(jsNum(numerator), jsNum(denominator))
}

func (r *Rational) typeName() string {
	return "Rational"
}

func (r *Rational) nValue() jsValue {
	return r.n
}

func (r *Rational) dValue() jsValue {
	return r.d
}

func (r *Rational) argList() []Expr {
	return []Expr{junkOf(r.n), junkOf(r.d)}
}

func constructorArg(args []Expr, index int) jsValue {
	if index >= len(args) {
		return jsUndefined
	}
	return junkToValue(args[index])
}

func (r *Rational) construct(args []Expr) Expr {
	return newRationalValue(constructorArg(args, 0), constructorArg(args, 1))
}

func (r *Rational) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	return jsNum(r.n.toNumber() / r.d.toNumber())
}

func (r *Rational) Print() string {
	return r.n.propertyToString() + "/" + r.d.propertyToString()
}

func (r *Rational) Tex() string {
	tex := "\\frac{" + jsNumberToString(math.Abs(r.n.toNumber())) + "}{" + r.d.propertyToString() + "}"
	if r.n.toNumber() < 0 {
		return "-" + tex
	}
	return tex
}

func (r *Rational) add(other Expr, opts *Options) Expr {
	if isRational(other) {
		otherN, otherD := numberN(other).toNumber(), numberD(other).toNumber()
		n, d := r.n.toNumber(), r.d.toNumber()
		return newRational(float64(n*otherD)+float64(d*otherN), d*otherD).Collect(nil)
	}
	return asNumExpr(other).add(r.self, opts)
}

func (r *Rational) mul(other Expr, opts *Options) Expr {
	if isRational(other) {
		otherN, otherD := numberN(other).toNumber(), numberD(other).toNumber()
		return newRational(r.n.toNumber()*otherN, r.d.toNumber()*otherD).Collect(nil)
	}
	return asNumExpr(other).mul(r.self, opts)
}

func (r *Rational) Collect(opts *Options) Expr {
	gcd := numFindGCD(r.n.toNumber(), r.d.toNumber())

	n := r.n.toNumber() / gcd
	d := r.d.toNumber() / gcd

	if d == 1 {
		return newInt(n)
	}
	return newRational(n, d)
}

func (r *Rational) Negate() Expr {
	return newRationalValue(jsNum(-r.n.toNumber()), r.d)
}

func (r *Rational) abs() Expr {
	return newRationalValue(jsNum(math.Abs(r.n.toNumber())), r.d)
}

func (r *Rational) FindGCD(factor Expr) Expr {
	guardStack()
	if isRational(factor) {
		factorN, factorD := numberN(factor).toNumber(), numberD(factor).toNumber()
		numerator := numFindGCD(r.n.toNumber()*factorD, factorN*r.d.toNumber())
		denominator := r.d.toNumber() * factorD
		return newRational(numerator, denominator).Collect(nil)
	}
	return factor.FindGCD(r.self)
}

func (r *Rational) raiseToThe(exp Expr, opts *Options) Expr {
	guardStack()
	if isInt(exp) {
		positive := exp.evalJS(nil, nil).toNumber() > 0
		abs := exp.abs().evalJS(nil, nil).toNumber()
		n := jsPow(r.n.toNumber(), abs)
		d := jsPow(r.d.toNumber(), abs)
		if positive {
			return newRational(n, d).Collect(nil)
		}
		return newRational(d, n).Collect(nil)
	}
	return newFloatValue(r.self.evalJS(nil, nil)).raiseToThe(exp, nil)
}

func (r *Rational) GetDenominator() Expr {
	return newIntValue(r.d)
}

func (r *Rational) isSimple() bool {
	return false
}

func (r *Rational) asRational() Expr {
	return r.self
}

type Int struct {
	Rational
}

func newIntValue(value jsValue) *Int {
	integer := &Int{}
	integer.n = value
	integer.d = jsNum(1)
	integer.self = integer
	return integer
}

func newInt(value float64) *Int {
	return newIntValue(jsNum(value))
}

func (i *Int) typeName() string {
	return "Int"
}

func (i *Int) argList() []Expr {
	return []Expr{junkOf(i.n)}
}

func (i *Int) construct(args []Expr) Expr {
	return newIntValue(constructorArg(args, 0))
}

func (i *Int) Print() string {
	return i.n.propertyToString()
}

func (i *Int) Tex() string {
	return i.n.propertyToString()
}

func (i *Int) Negate() Expr {
	return newInt(-i.n.toNumber())
}

func (i *Int) abs() Expr {
	return newInt(math.Abs(i.n.toNumber()))
}

func (i *Int) isSimple() bool {
	return true
}

func (i *Int) FindGCD(factor Expr) Expr {
	guardStack()
	if isInt(factor) {
		return newInt(numFindGCD(i.n.toNumber(), numberN(factor).toNumber()))
	}
	return factor.FindGCD(i.self)
}

func intCreate(value float64) Expr {
	return addHint(newInt(value), "entered")
}

type Float struct {
	num
	n jsValue
}

func newFloatValue(value jsValue) *Float {
	float := &Float{n: value}
	float.self = float
	return float
}

func newFloat(value float64) *Float {
	return newFloatValue(jsNum(value))
}

func (f *Float) typeName() string {
	return "Float"
}

func (f *Float) nValue() jsValue {
	return f.n
}

func (f *Float) dValue() jsValue {
	return jsUndefined
}

func (f *Float) argList() []Expr {
	return []Expr{junkOf(f.n)}
}

func (f *Float) construct(args []Expr) Expr {
	return newFloatValue(constructorArg(args, 0))
}

func (f *Float) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	return f.n
}

func (f *Float) Print() string {
	return f.n.propertyToString()
}

func (f *Float) Tex() string {
	return f.n.propertyToString()
}

func (f *Float) add(other Expr, opts *Options) Expr {
	if opts.preciseFloats() {
		sum := jsAdd(f.n, other.evalJS(nil, nil))
		return floatToDecimalPlaces(sum, math.Max(f.getDecimalPlaces(), asNumExpr(other).getDecimalPlaces()))
	}
	return newFloatValue(jsAdd(f.n, other.evalJS(nil, nil))).Collect(nil)
}

func (f *Float) mul(other Expr, opts *Options) Expr {
	if opts.preciseFloats() {
		product := jsNum(f.n.toNumber() * other.evalJS(nil, nil).toNumber())
		return floatToDecimalPlaces(product, f.getDecimalPlaces()+asNumExpr(other).getDecimalPlaces())
	}
	return newFloat(f.n.toNumber() * other.evalJS(nil, nil).toNumber()).Collect(nil)
}

func (f *Float) Collect(opts *Options) Expr {
	return f
}

func (f *Float) Negate() Expr {
	return newFloat(-f.n.toNumber())
}

func (f *Float) abs() Expr {
	return newFloat(math.Abs(f.n.toNumber()))
}

func (f *Float) FindGCD(factor Expr) Expr {
	guardStack()
	if isNum(factor) {
		gcd := numFindGCD(f.self.evalJS(nil, nil).toNumber(), factor.evalJS(nil, nil).toNumber())
		return newFloat(gcd).Collect(nil)
	}
	return factor.FindGCD(f.self)
}

func (f *Float) raiseToThe(exp Expr, opts *Options) Expr {
	guardStack()
	if opts.preciseFloats() && isInt(exp) && numberN(exp).toNumber() > 1 {
		return floatToDecimalPlaces(
			newPow(f, exp).evalJS(nil, nil),
			f.getDecimalPlaces()*numberN(exp).toNumber(),
		)
	}
	return newFloatValue(newPow(f, exp).evalJS(nil, nil)).Collect(nil)
}

func (f *Float) asRational() Expr {
	text := f.n.propertyToString()
	parts := strings.Split(text, ".")
	if len(parts) == 1 {
		return newRationalValue(f.n, jsNum(1))
	}
	numerator := jsStringToNumber(strings.Join(parts, ""))
	denominator := jsPow(10, float64(utf16Length(parts[1])))
	return newRational(numerator, denominator).Collect(nil)
}

func (f *Float) GetDenominator() Expr {
	return f.asRational().GetDenominator()
}

func (f *Float) isSimple() bool {
	return true
}

func floatCreate(value float64) Expr {
	return addHint(newFloat(value), "entered")
}

func floatToDecimalPlaces(value jsValue, places float64) Expr {
	digits := math.Min(places, 20)
	if math.IsNaN(digits) {
		digits = 0
	}
	digits = math.Trunc(digits)
	if value.kind != jsNumberKind {
		throwTypeError("n.toFixed is not a function")
	}
	if digits < 0 || digits > 100 {
		throwRangeError("toFixed() digits argument must be between 0 and 100")
	}
	return newFloat(jsStringToNumber(value.toFixed(int(digits)))).Collect(nil)
}

var (
	numNeg  = addHint(newInt(-1), "negate")
	numSub  = addHint(newInt(-1), "subtract")
	numDiv  = addHint(newInt(-1), "divide")
	numSqrt = addHint(newRational(1, 2), "root")
	numZero = Expr(newInt(0))
	numOne  = Expr(newInt(1))
	numTen  = Expr(newInt(10))
)
