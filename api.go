package cas

import "sync/atomic"

func Parse(input string, opts *ParseOptions) (Expr, error) {
	return parseInternal(input, opts)
}

func UnitParse(input string) (result *UnitParseResult, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			result = nil
			err = recoveredError(recovered)
		}
	}()
	return unitParseInternal(input), nil
}

type CompareOptions struct {
	Form     bool
	Simplify bool
}

type CompareResult struct {
	Equal              bool
	Message            string
	WrongVariableCase  bool
	WrongVariableNames bool
}

const (
	messageWrongCase     = "Check your variables; one or more are using the wrong case (upper or lower)."
	messageWrongLetter   = "Check your variables; you may have used the wrong letter for one or more of them."
	messageWrongForm     = "Your answer is not in the correct form."
	messageNotSimplified = "Your answer is not fully expanded and simplified."
)

func compareInternal(expr1, expr2 Expr, opts *CompareOptions) CompareResult {
	options := CompareOptions{}
	if opts != nil {
		options = *opts
	}

	vars := expr1.SameVars(expr2)
	if !vars.Equal {
		message := messageWrongLetter
		if vars.EqualIgnoringCase {
			message = messageWrongCase
		}
		return CompareResult{
			Equal:              false,
			WrongVariableCase:  vars.EqualIgnoringCase,
			WrongVariableNames: !vars.EqualIgnoringCase,
			Message:            message,
		}
	}

	if !expr1.Compare(expr2) {
		return CompareResult{Equal: false}
	}

	if options.Form && !expr1.SameForm(expr2) {
		return CompareResult{Equal: false, Message: messageWrongForm}
	}

	if options.Simplify && !expr1.IsSimplified() {
		return CompareResult{Equal: false, Message: messageNotSimplified}
	}

	return CompareResult{Equal: true}
}

func Compare(expr1, expr2 Expr, opts *CompareOptions) (result CompareResult, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			result = CompareResult{}
			err = recoveredError(recovered)
		}
	}()
	return compareInternal(expr1, expr2, opts), nil
}

func NewAdd(terms ...Expr) *Add {
	return newAddList(concatTerms(terms))
}

func NewMul(terms ...Expr) *Mul {
	return newMulList(concatTerms(terms))
}

func NewPow(base, exp Expr) *Pow {
	return newPow(base, exp)
}

func NewLog(base, power Expr) *Log {
	return newLog(base, power)
}

func NewEq(left Expr, sign string, right Expr) *Eq {
	return newEq(left, sign, right)
}

func NewTrig(kind string, arg Expr) *Trig {
	return newTrig(kind, arg)
}

func NewAbs(arg Expr) *Abs {
	return newAbs(arg)
}

func NewFunc(symbol string, arg Expr) *Func {
	return newFunc(symbol, arg)
}

func NewVar(symbol string, subscript Expr) *Var {
	return newVar(symbol, subscript)
}

func NewConst(symbol string) *Const {
	return newConst(symbol)
}

func NewUnit(symbol string) *Unit {
	return newUnit(symbol)
}

func NewRational(numerator, denominator float64) *Rational {
	return newRational(numerator, denominator)
}

func NewInt(value float64) *Int {
	return newInt(value)
}

func NewFloat(value float64) *Float {
	return newFloat(value)
}

func Zero() Expr {
	return numZero
}

func One() Expr {
	return numOne
}

var defaultDialect = int32(DialectKAS)

func SetDefaultDialect(dialect Dialect) {
	if dialect == DialectDefault {
		dialect = DialectKAS
	}
	atomic.StoreInt32(&defaultDialect, int32(dialect))
}

func resolveDialect(opts *ParseOptions) Dialect {
	if opts != nil && opts.Dialect != DialectDefault {
		return opts.Dialect
	}
	return Dialect(atomic.LoadInt32(&defaultDialect))
}

func SetRandomSource(random func() float64) {
	if random == nil {
		randomSource.Store(nil)
		return
	}
	randomSource.Store(&random)
}

type FloatModel int32

const (
	FloatModelNative FloatModel = iota
	FloatModelFused
	FloatModelUnfused
)

func SetFloatModel(model FloatModel) {
	switch model {
	case FloatModelFused:
		fusedMath.Store(true)
	case FloatModelUnfused:
		fusedMath.Store(false)
	default:
		fusedMath.Store(nativeFusedMath)
	}
}

func (e *Eq) AsExpr(unfactored bool) Expr {
	return e.asExpr(unfactored)
}

func (e *Eq) SolveLinearEquationForVariable(variable *Var) Expr {
	return e.solveLinearEquationForVariable(variable)
}

func (e *Eq) IsEquality() bool {
	return e.isEquality()
}
