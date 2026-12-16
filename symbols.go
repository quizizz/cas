package cas

import (
	"math"
	"reflect"
)

type jsVars map[string]jsValue

func toJSValue(value interface{}) jsValue {
	switch typed := value.(type) {
	case nil:
		return jsUndefined
	case float64:
		return jsNum(typed)
	case string:
		return jsStr(typed)
	case jsValue:
		return typed
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return jsNum(float64(reflected.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return jsNum(float64(reflected.Uint()))
	case reflect.Float32, reflect.Float64:
		return jsNum(reflected.Float())
	case reflect.String:
		return jsStr(reflected.String())
	}
	return jsObject
}

func toJSVars(vars Vars) jsVars {
	if vars == nil {
		return nil
	}
	converted := make(jsVars, len(vars))
	for name, value := range vars {
		converted[name] = toJSValue(value)
	}
	return converted
}

func (v jsVars) lookup(name string) jsValue {
	if v == nil {
		throwTypeError("Cannot read properties of undefined (reading '" + name + "')")
	}
	value, ok := v[name]
	if !ok {
		return jsUndefined
	}
	return value
}

type symbol struct {
	node
}

func (s *symbol) needsExplicitMul() bool {
	return false
}

func (s *symbol) FindGCD(factor Expr) Expr {
	guardStack()
	if isSymbol(factor) || isNum(factor) {
		if s.self.Equals(factor) {
			return s.self
		}
		return numOne
	}
	return factor.FindGCD(s.self)
}

type Func struct {
	symbol
	name string
	arg  Expr
}

func newFunc(name string, arg Expr) *Func {
	function := &Func{name: name, arg: arg}
	function.self = function
	return function
}

func (f *Func) typeName() string {
	return "Func"
}

func (f *Func) argList() []Expr {
	return []Expr{junkString(f.name), f.arg}
}

func (f *Func) construct(args []Expr) Expr {
	return newFunc(junkToValue(args[0]).toString(), args[1])
}

func (f *Func) Print() string {
	return f.name + "(" + f.arg.Print() + ")"
}

func (f *Func) Tex() string {
	return f.name + "(" + f.arg.Tex() + ")"
}

func (f *Func) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	definition := vars.lookup(f.name)
	newVars := make(jsVars, len(vars)+2)
	for name, value := range vars {
		newVars[name] = value
	}
	depth := vars[functionDepthKey].num + 1
	if depth > maxFunctionDepth {
		throwRangeError("Maximum call stack size exceeded")
	}
	newVars[functionDepthKey] = jsNum(depth)
	newVars["x"] = f.arg.evalJS(vars, opts)
	if definition.kind != jsStringKind {
		return jsObject
	}
	parsed, err := parseInternal(definition.str, opts)
	if err != nil {
		return jsObject
	}
	return parsed.evalJS(newVars, opts)
}

func (f *Func) Codegen() string {
	return "vars[\"" + f.name + "\"](" + f.arg.Codegen() + ")"
}

func (f *Func) GetUnits() []UnitPower {
	return f.arg.GetUnits()
}

func (f *Func) GetVars(excludeFunc bool) []string {
	if excludeFunc {
		return f.arg.GetVars(false)
	}
	union := uniqueStrings(append(append([]string{}, f.arg.GetVars(false)...), f.name))
	return sortJSStrings(union)
}

func (f *Func) GetConsts() []string {
	return f.arg.GetConsts()
}

type Var struct {
	symbol
	name      string
	subscript Expr
}

func newVar(name string, subscript Expr) *Var {
	variable := &Var{name: name, subscript: subscript}
	variable.self = variable
	return variable
}

func (v *Var) typeName() string {
	return "Var"
}

func (v *Var) argList() []Expr {
	if v.subscript == nil {
		return []Expr{junkString(v.name), junkUndefinedValue}
	}
	return []Expr{junkString(v.name), v.subscript}
}

func (v *Var) construct(args []Expr) Expr {
	var subscript Expr
	if len(args) > 1 && !isJunkUndefined(args[1]) {
		subscript = args[1]
	}
	return newVar(junkToValue(args[0]).toString(), subscript)
}

func (v *Var) exprArgs() []Expr {
	return nil
}

func (v *Var) recurse(f func(Expr) Expr) Expr {
	return v
}

func (v *Var) Print() string {
	sub := ""
	if v.subscript != nil {
		sub = "_(" + v.subscript.Print() + ")"
	}
	return v.name + sub
}

func (v *Var) prettyPrint() string {
	sub := v.subscript
	if sub != nil && (isNum(sub) || isSymbol(sub)) {
		return v.name + "_" + sub.Print()
	}
	return v.Print()
}

func (v *Var) Tex() string {
	sub := ""
	if v.subscript != nil {
		sub = "_{" + v.subscript.Tex() + "}"
	}
	prefix := ""
	if utf16Length(v.name) > 1 {
		prefix = "\\"
	}
	return prefix + v.name + sub
}

func (v *Var) Repr() string {
	return "Var(" + v.Print() + ")"
}

func (v *Var) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	return vars.lookup(v.prettyPrint())
}

func (v *Var) Codegen() string {
	return "vars[\"" + v.prettyPrint() + "\"]"
}

func (v *Var) GetVars(excludeFunc bool) []string {
	return []string{v.prettyPrint()}
}

func (v *Var) IsPositive() bool {
	return false
}

type Const struct {
	symbol
	name string
}

func newConst(name string) *Const {
	constant := &Const{name: name}
	constant.self = constant
	return constant
}

var constE = newConst("e")

func (c *Const) typeName() string {
	return "Const"
}

func (c *Const) argList() []Expr {
	return []Expr{junkString(c.name)}
}

func (c *Const) construct(args []Expr) Expr {
	return newConst(junkToValue(args[0]).toString())
}

func (c *Const) recurse(f func(Expr) Expr) Expr {
	return c
}

func (c *Const) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	switch c.name {
	case "pi":
		return jsNum(math.Pi)
	case "e":
		return jsNum(math.E)
	}
	return jsUndefined
}

func (c *Const) hasValue() bool {
	return c.name == "pi" || c.name == "e"
}

func lacksOutput(expr Expr) bool {
	constant, ok := expr.(*Const)
	return ok && !constant.hasValue()
}

func (c *Const) Codegen() string {
	switch c.name {
	case "pi":
		return "Math.PI"
	case "e":
		return "Math.E"
	}
	return "undefined"
}

func (c *Const) Print() string {
	return c.name
}

func (c *Const) Tex() string {
	switch c.name {
	case "pi":
		return "\\pi "
	case "e":
		return "e"
	}
	return "undefined"
}

func (c *Const) IsPositive() bool {
	return c.evalJS(nil, nil).toNumber() > 0
}

func (c *Const) abs() Expr {
	if c.evalJS(nil, nil).toNumber() > 0 {
		return c
	}
	return handleNegative(c, "")
}

func (c *Const) GetConsts() []string {
	return []string{c.Print()}
}

type Unit struct {
	symbol
	name string
}

func newUnit(name string) *Unit {
	unit := &Unit{name: name}
	unit.self = unit
	return unit
}

func (u *Unit) typeName() string {
	return "Unit"
}

func (u *Unit) argList() []Expr {
	return []Expr{junkString(u.name)}
}

func (u *Unit) construct(args []Expr) Expr {
	return newUnit(junkToValue(args[0]).toString())
}

func (u *Unit) recurse(f func(Expr) Expr) Expr {
	return u
}

func (u *Unit) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	return jsNum(1)
}

func (u *Unit) GetUnits() []UnitPower {
	return []UnitPower{{Unit: u.name, Pow: 1}}
}

func (u *Unit) Codegen() string {
	return "1"
}

func (u *Unit) Print() string {
	return u.name
}

func (u *Unit) Tex() string {
	return u.name
}

func (u *Unit) Collect(opts *Options) Expr {
	guardStack()
	tables := units()
	if _, ok := tables.base[u.name]; ok {
		return u
	}
	if derived, ok := tables.derived[u.name]; ok {
		return derived.conversion
	}
	throwError("could not understand unit: " + u.name)
	return nil
}
