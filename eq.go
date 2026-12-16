package cas

import "strings"

type Eq struct {
	node
	left  Expr
	kind  string
	right Expr
}

func newEq(left Expr, kind string, right Expr) *Eq {
	eq := &Eq{left: left, kind: kind, right: right}
	eq.self = eq
	return eq
}

func (e *Eq) typeName() string {
	return "Eq"
}

func (e *Eq) argList() []Expr {
	return []Expr{e.left, junkString(e.kind), e.right}
}

func (e *Eq) construct(args []Expr) Expr {
	return newEq(args[0], junkToValue(args[1]).toString(), args[2])
}

func (e *Eq) needsExplicitMul() bool {
	return false
}

func (e *Eq) Print() string {
	return e.left.Print() + e.kind + e.right.Print()
}

var eqSigns = map[string]string{
	"=":  " = ",
	"<":  " < ",
	">":  " > ",
	"<>": " \\ne ",
	"<=": " \\le ",
	">=": " \\ge ",
}

func (e *Eq) Tex() string {
	left := e.left.Tex()
	sign, ok := eqSigns[e.kind]
	if !ok {
		sign = "undefined"
	}
	return left + sign + e.right.Tex()
}

func (e *Eq) Normalize() Expr {
	guardStack()
	eq := e.self.recurse(func(child Expr) Expr { return child.Normalize() }).(*Eq)

	if eq.kind == ">" || eq.kind == ">=" {
		return newEq(eq.right, strings.Replace(eq.kind, ">", "<", 1), eq.left)
	}
	return eq
}

func (e *Eq) asExpr(unfactored bool) Expr {
	isZero := func(expr Expr) bool {
		return isNum(expr) && asNumExpr(expr).isSimple() && expr.evalJS(nil, nil).strictEqualsNumber(0)
	}

	var terms []Expr

	if leftAdd, ok := e.left.(*Add); ok {
		leftAdd.requireArray("concat")
		terms = concatTerms(leftAdd.terms)
	} else if !isZero(e.left) {
		terms = []Expr{e.left}
	}

	if isAdd(e.right) {
		negatedTerms, _ := seqTerms(e.right.Negate())
		terms = concatTerms(terms, negatedTerms...)
	} else if !isZero(e.right) {
		terms = concatTerms(terms, e.right.Negate())
	}

	isInequality := !e.isEquality()

	precise := &Options{PreciseFloats: true}
	collected := make([]Expr, len(terms))
	for i, term := range terms {
		collected[i] = term.Collect(precise)
	}
	terms = collected

	for i := 0; i < len(terms); i++ {
		denominator := terms[i].GetDenominator()

		if isInequality && !denominator.IsPositive() {
			denominator = denominator.AsPositiveFactor()
		}

		if !denominator.Equals(numOne) {
			multiplied := make([]Expr, len(terms))
			for j, term := range terms {
				multiplied[j] = mulCreateOrAppend(term, denominator).Simplify(&Options{Once: true, PreciseFloats: true})
			}
			terms = multiplied
		}
	}

	add := newAddList(terms).flatten()
	if unfactored {
		return add
	}
	return e.divideThrough(add)
}

func (e *Eq) divideThrough(expr Expr) Expr {
	isInequality := !e.isEquality()

	simplified := expr.Simplify(&Options{Once: true})
	factored := simplified.Factor(&Options{KeepNegative: isInequality})

	factoredMul, ok := factored.(*Mul)
	if !ok {
		return expr
	}

	terms := factoredMul.terms

	var adds, others []Expr
	for _, term := range terms {
		if isAdd(term) {
			adds = append(adds, term)
		} else {
			others = append(others, term)
		}
	}

	if len(adds) > 0 && e.isEquality() {
		return newMulList(adds).flatten()
	}

	denominator := others

	if len(adds) == 0 {
		var withoutVars []Expr
		for _, term := range denominator {
			if len(term.GetVars(false)) == 0 {
				withoutVars = append(withoutVars, term)
			}
		}
		denominator = withoutVars
	}

	if isInequality {
		positive := make([]Expr, len(denominator))
		for i, term := range denominator {
			positive[i] = term.AsPositiveFactor()
		}
		denominator = positive
	}

	var inverses []Expr
	for _, term := range denominator {
		if !term.Equals(numOne) {
			inverses = append(inverses, term)
		}
	}
	for i, term := range inverses {
		inverses[i] = newPow(term, numDiv)
	}

	factoredMul.requireArray("concat")
	dividedResult := newMulList(concatTerms(terms, inverses...)).Collect(nil)

	if dividedResult.Equals(factored) {
		return simplified
	}
	return dividedResult
}

func (e *Eq) isEquality() bool {
	return e.kind == "=" || e.kind == "<>"
}

func (e *Eq) Compare(other Expr) bool {
	if !isEq(other) {
		return false
	}

	eq1 := e.self.Normalize().(*Eq)
	eq2 := other.Normalize().(*Eq)

	if eq1.kind != eq2.kind {
		return false
	}

	expr1 := eq1.divideThrough(eq1.asExpr(true).Collect(nil))
	expr2 := eq2.divideThrough(eq2.asExpr(true).Collect(nil))

	if eq1.isEquality() {
		return expr1.Compare(expr2) || expr1.Compare(handleNegative(expr2, ""))
	}
	return expr1.Compare(expr2)
}

func (e *Eq) SameForm(other Expr) bool {
	eq1 := e.self.Normalize().(*Eq)
	eq2, ok := other.Normalize().(*Eq)
	if !ok {
		throwTypeError("Cannot read properties of undefined (reading 'strip')")
	}

	same := eq1.left.SameForm(eq2.left) && eq1.right.SameForm(eq2.right)

	if eq1.isEquality() {
		return same || (eq1.left.SameForm(eq2.right) && eq1.right.SameForm(eq2.left))
	}
	return same
}

func (e *Eq) IsSimplified() bool {
	expr := e.asExpr(true)
	simplified := e.divideThrough(expr).Simplify(nil)
	return expr.Equals(simplified) && e.left.IsSimplified() && e.right.IsSimplified()
}

func (e *Eq) solveLinearEquationForVariable(variable *Var) Expr {
	expr := e.asExpr(false)
	add, ok := expr.(*Add)
	if !ok || len(add.terms) != 2 {
		throwError("Can only handle linear equations of the form a + bx (= 0)")
	}

	hasVar := func(term Expr) bool {
		return has(term, isVar) && containsString(term.GetVars(false), variable.name)
	}

	var a, b Expr

	if hasVar(add.terms[0]) {
		a = handleNegative(add.terms[1], "")
		b = handleDivide(add.terms[0], variable)
	} else {
		a = handleNegative(add.terms[0], "")
		b = handleDivide(add.terms[1], variable)
	}

	return handleDivide(a, b).Simplify(nil)
}
