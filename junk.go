package cas

type junkKind uint8

const (
	junkUndefinedKind junkKind = iota
	junkPrimitiveKind
	junkObjectKind
)

type junk struct {
	kind  junkKind
	value jsValue
}

var junkUndefinedValue Expr = &junk{kind: junkUndefinedKind, value: jsUndefined}
var junkObjectValue Expr = &junk{kind: junkObjectKind, value: jsObject}

func junkOf(value jsValue) Expr {
	switch value.kind {
	case jsUndefinedKind:
		return junkUndefinedValue
	case jsObjectKind:
		return junkObjectValue
	}
	return &junk{kind: junkPrimitiveKind, value: value}
}

func junkString(s string) Expr {
	return &junk{kind: junkPrimitiveKind, value: jsStr(s)}
}

func isJunk(e Expr) bool {
	_, ok := e.(*junk)
	return ok
}

func isJunkString(e Expr) bool {
	j, ok := e.(*junk)
	return ok && j.kind == junkPrimitiveKind && j.value.kind == jsStringKind
}

func isJunkUndefined(e Expr) bool {
	j, ok := e.(*junk)
	return ok && j.kind == junkUndefinedKind
}

func junkToValue(e Expr) jsValue {
	if j, ok := e.(*junk); ok {
		return j.value
	}
	return jsObject
}

func (j *junk) fail() {
	if j.kind == junkUndefinedKind {
		throwTypeError("Cannot read properties of undefined")
	}
	throwTypeError("value is not an expression")
}

func (j *junk) core() *node                                    { j.fail(); return nil }
func (j *junk) hints() *hints                                  { j.fail(); return nil }
func (j *junk) typeName() string                               { j.fail(); return "" }
func (j *junk) argList() []Expr                                { j.fail(); return nil }
func (j *junk) construct(args []Expr) Expr                     { j.fail(); return nil }
func (j *junk) recurse(f func(Expr) Expr) Expr                 { j.fail(); return nil }
func (j *junk) ownValues() []Expr                              { return nil }
func (j *junk) exprArgs() []Expr                               { j.fail(); return nil }
func (j *junk) evalJS(vars jsVars, opts *ParseOptions) jsValue { j.fail(); return jsUndefined }
func (j *junk) compileJS() compiledExpr                        { j.fail(); return nil }
func (j *junk) raiseToThe(exp Expr, opts *Options) Expr        { j.fail(); return nil }
func (j *junk) isSubtract() bool                               { j.fail(); return false }
func (j *junk) isDivide() bool                                 { j.fail(); return false }
func (j *junk) isRoot() bool                                   { j.fail(); return false }
func (j *junk) needsExplicitMul() bool                         { j.fail(); return false }
func (j *junk) asMul() Expr                                    { j.fail(); return nil }
func (j *junk) completeParse() Expr                            { j.fail(); return nil }
func (j *junk) abs() Expr                                      { j.fail(); return nil }
func (j *junk) Eval(vars Vars, opts *ParseOptions) float64     { j.fail(); return 0 }
func (j *junk) Compile() func(vars Vars) float64               { j.fail(); return nil }
func (j *junk) Codegen() string                                { j.fail(); return "" }
func (j *junk) Print() string                                  { j.fail(); return "" }
func (j *junk) Tex() string                                    { j.fail(); return "" }
func (j *junk) AsTex(opts *TexOptions) string                  { j.fail(); return "" }
func (j *junk) Repr() string                                   { j.fail(); return "" }
func (j *junk) Strip() Expr                                    { j.fail(); return nil }
func (j *junk) Normalize() Expr                                { j.fail(); return nil }
func (j *junk) Expand() Expr                                   { j.fail(); return nil }
func (j *junk) Factor(opts *Options) Expr                      { j.fail(); return nil }
func (j *junk) Collect(opts *Options) Expr                     { j.fail(); return nil }
func (j *junk) Equals(other Expr) bool                         { j.fail(); return false }
func (j *junk) Simplify(opts *Options) Expr                    { j.fail(); return nil }
func (j *junk) IsSimplified() bool                             { j.fail(); return false }
func (j *junk) GetVars(excludeFunc bool) []string              { j.fail(); return nil }
func (j *junk) GetConsts() []string                            { j.fail(); return nil }
func (j *junk) GetUnits() []UnitPower                          { j.fail(); return nil }
func (j *junk) SameVars(other Expr) VarsComparison             { j.fail(); return VarsComparison{} }
func (j *junk) Compare(other Expr) bool                        { j.fail(); return false }
func (j *junk) PartialEval(vars Vars) Expr                     { j.fail(); return nil }
func (j *junk) SameForm(other Expr) bool                       { j.fail(); return false }
func (j *junk) FindGCD(factor Expr) Expr                       { j.fail(); return nil }
func (j *junk) GetDenominator() Expr                           { j.fail(); return nil }
func (j *junk) IsPositive() bool                               { j.fail(); return false }
func (j *junk) IsNegative() bool                               { j.fail(); return false }
func (j *junk) AsPositiveFactor() Expr                         { j.fail(); return nil }
func (j *junk) Negate() Expr                                   { j.fail(); return nil }
