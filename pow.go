package cas

import (
	"math"
	"strconv"
)

type Pow struct {
	node
	base Expr
	exp  Expr
}

func newPow(base, exp Expr) *Pow {
	pow := &Pow{base: base, exp: exp}
	pow.self = pow
	return pow
}

func (p *Pow) typeName() string {
	return "Pow"
}

func (p *Pow) argList() []Expr {
	return []Expr{p.base, p.exp}
}

func (p *Pow) construct(args []Expr) Expr {
	return newPow(args[0], args[1])
}

func (p *Pow) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	pollTimeLimit()
	evaledBase := p.base.evalJS(vars, opts).toNumber()
	evaledExp := p.exp.evalJS(vars, opts).toNumber()

	if evaledBase < 0 {
		simplifiedExp := p.exp.Simplify(nil)

		if float, ok := simplifiedExp.(*Float); ok {
			num := float.n
			rounded := jsStringToNumber(num.toFixed(0))
			decimals := float64(utf16Length(jsNumberToString(num.toNumber()-rounded)) - 2)
			denominator := jsPow(10, decimals)
			rationalExp := newRational(num.toNumber()*denominator, denominator)
			simplifiedExp = rationalExp.Simplify(nil)
		}
		if isRational(simplifiedExp) {
			oddDenominator := math.Mod(math.Abs(numberD(simplifiedExp).toNumber()), 2) == 1
			if oddDenominator {
				oddNumerator := math.Mod(math.Abs(numberN(simplifiedExp).toNumber()), 2) == 1
				sign := 1.0
				if oddNumerator {
					sign = -1.0
				}
				return jsNum(sign * jsPow(-1*evaledBase, evaledExp))
			}
		}
	}
	return jsNum(jsPow(evaledBase, evaledExp))
}

func (p *Pow) GetUnits() []UnitPower {
	baseUnits := p.base.GetUnits()
	units := make([]UnitPower, len(baseUnits))
	for i, unit := range baseUnits {
		units[i] = UnitPower{Unit: unit.Unit, Pow: unit.Pow * propertyN(p.exp).toNumber()}
	}
	return units
}

func (p *Pow) Codegen() string {
	return "Math.pow(" + p.base.Codegen() + ", " + p.exp.Codegen() + ")"
}

func (p *Pow) Print() string {
	base := p.base.Print()
	if isSeq(p.base) || isPow(p.base) {
		base = "(" + base + ")"
	}
	return base + "^(" + p.exp.Print() + ")"
}

func (p *Pow) Tex() string {
	if p.isDivide() {
		return "\\frac{1}{" + p.asDivide().Tex() + "}"
	}
	if p.isRoot() {
		if !numberN(p.exp).strictEqualsNumber(1) {
			throwError("Node marked with hint 'root' does not have exponent of form 1/x.")
		}
		denominator := numberD(p.exp)
		if denominator.strictEqualsNumber(2) {
			return "\\sqrt{" + p.base.Tex() + "}"
		}
		return "\\sqrt[" + denominator.toString() + "]{" + p.base.Tex() + "}"
	}
	if trig, ok := p.base.(*Trig); ok && !trig.isInverse() && isNum(p.exp) && asNumExpr(p.exp).isSimple() && p.exp.evalJS(nil, nil).toNumber() >= 0 {
		function, arg := trig.texSplit()
		return function + "^{" + p.exp.Tex() + "}" + arg
	}
	base := p.base.Tex()
	if isSeq(p.base) || isPow(p.base) || (isNum(p.base) && !asNumExpr(p.base).isSimple()) {
		base = "(" + base + ")"
	} else if isTrig(p.base) || isLog(p.base) {
		base = "[" + base + "]"
	}
	return base + "^{" + p.exp.Tex() + "}"
}

func (p *Pow) needsExplicitMul() bool {
	if p.isRoot() {
		return false
	}
	return p.base.needsExplicitMul()
}

func (p *Pow) Expand() Expr {
	guardStack()
	pow := p.self.recurse(func(e Expr) Expr { return e.Expand() }).(*Pow)

	if baseMul, ok := pow.base.(*Mul); ok {
		terms := make([]Expr, len(baseMul.terms))
		for i, term := range baseMul.terms {
			terms[i] = newPow(term, pow.exp)
		}
		return newMulList(terms).Expand()
	}

	if isAdd(pow.base) && isInt(pow.exp) && pow.exp.abs().evalJS(nil, nil).toNumber() > 1 {
		positive := pow.exp.evalJS(nil, nil).toNumber() > 0
		n := pow.exp.abs().evalJS(nil, nil).toNumber()

		signed := func(mul Expr) Expr {
			if positive {
				return mul
			}
			return newPow(mul, numDiv)
		}

		cache := map[float64]Expr{1: pow.base}
		for i := 2.0; i <= n; i *= 2 {
			mul := newMul(cache[i/2], cache[i/2])
			cache[i] = mul.Expand().Collect(nil)
		}

		if cached, ok := cache[n]; ok {
			return signed(cached)
		}

		if n != math.Floor(n) || n >= 9007199254740992 {
			throwTypeError("cannot expand a non-integer power")
		}
		binary := strconv.FormatInt(int64(n), 2)
		var picked []Expr
		for i := len(binary) - 1; i >= 0; i-- {
			if binary[i] == '1' {
				picked = append(picked, cache[math.Ldexp(1, len(binary)-i-1)])
			}
		}

		mul := newMulList(picked).Expand().Collect(nil)
		return signed(mul)
	}

	if expAdd, ok := pow.exp.(*Add); ok {
		terms := make([]Expr, len(expAdd.terms))
		for i, term := range expAdd.terms {
			terms[i] = newPow(pow.base, term).Expand()
		}
		return newMulList(terms).Expand()
	}

	return pow
}

func (p *Pow) Factor(opts *Options) Expr {
	guardStack()
	pow := p.self.recurse(func(e Expr) Expr { return e.Factor(nil) }).(*Pow)
	if baseMul, ok := pow.base.(*Mul); ok {
		terms := make([]Expr, len(baseMul.terms))
		for i, term := range baseMul.terms {
			if isInt(term) && pow.exp.Equals(numDiv) {
				terms[i] = newRationalValue(jsNum(1), numberN(term))
			} else {
				terms[i] = newPow(term, pow.exp)
			}
		}
		return newMulList(terms)
	}
	return pow
}

func (p *Pow) Collect(opts *Options) Expr {
	guardStack()
	if inner, ok := p.base.(*Pow); ok {
		base := inner.base
		exp := mulCreateOrAppend(inner.exp, p.exp)
		return newPow(base, exp).Collect(opts)
	}

	pow := p.self.recurse(func(e Expr) Expr { return e.Collect(opts) }).(*Pow)

	isSimilarLog := func(term Expr) bool {
		logarithm, ok := term.(*Log)
		return ok && logarithm.base.Equals(pow.base)
	}

	if isNum(pow.exp) && pow.exp.evalJS(nil, nil).strictEqualsNumber(0) {
		return numOne
	}
	if isNum(pow.exp) && pow.exp.evalJS(nil, nil).strictEqualsNumber(1) {
		return pow.base
	}
	if isSimilarLog(pow.exp) {
		return pow.exp.(*Log).power
	}
	if expMul, ok := pow.exp.(*Mul); ok {
		var similar Expr
		for _, term := range expMul.terms {
			if isSimilarLog(term) {
				similar = term
				break
			}
		}
		if similar != nil {
			base := similar.(*Log).power
			exp := flatten(expMul.replaceTerm(similar))
			return newPow(base, exp).Collect(opts)
		}
	}
	if isNum(pow.base) && isNum(pow.exp) {
		if opts.preciseFloats() {
			exp := asNumExpr(pow.exp).asRational()
			expN, expD := numberN(exp), numberD(exp)
			decimalsInBase := asNumExpr(pow.base).getDecimalPlaces()
			root := newPow(pow.base, newRationalValue(jsNum(1), expD))
			decimalsInRoot := asNumExpr(root.Collect(nil)).getDecimalPlaces()

			if decimalsInRoot > decimalsInBase {
				newBase := newPow(pow.base, newIntValue(expN)).Collect(nil)
				return newPow(newBase, newRationalValue(jsNum(1), expD))
			}
		}
		return pow.base.raiseToThe(pow.exp, opts)
	}
	return pow
}

func (p *Pow) isDivide() bool {
	isDiv := func(arg Expr) bool {
		return isNum(arg) && arg.hints().divide
	}
	if isDiv(p.exp) {
		return true
	}
	if expMul, ok := p.exp.(*Mul); ok {
		for _, term := range expMul.terms {
			if isDiv(term) {
				return true
			}
		}
	}
	return false
}

func (p *Pow) asDivide() Expr {
	if isNum(p.exp) {
		if p.exp.evalJS(nil, nil).strictEqualsNumber(-1) {
			return p.base
		}
		negated := p.exp.Negate()
		copied := p.exp.hints().clone()
		copied.divide = false
		negated.core().ownHints = copied
		return newPow(p.base, negated)
	}
	if expMul, ok := p.exp.(*Mul); ok {
		return newPow(p.base, expMul.factorOut())
	}
	throwError("called asDivide() on an Expr that wasn't a Num or Mul")
	return nil
}

func (p *Pow) isRoot() bool {
	return isRational(p.exp) && p.exp.hints().root
}

func (p *Pow) GetDenominator() Expr {
	guardStack()
	if isNum(p.exp) && p.exp.evalJS(nil, nil).strictEqualsNumber(-1) {
		return flatten(mulCreateOrAppend(p.base, p.base.GetDenominator()))
	}
	if p.exp.IsNegative() {
		pow := newPow(p.base, handleNegative(p.exp, "").Collect(nil))
		return flatten(mulCreateOrAppend(pow, pow.Collect(nil).GetDenominator()))
	}
	if isNum(p.base) {
		return newPow(p.base.GetDenominator(), p.exp).Collect(nil)
	}
	return numOne
}

func (p *Pow) FindGCD(factor Expr) Expr {
	guardStack()
	var base, exp Expr
	if factorPow, ok := factor.(*Pow); ok {
		base = factorPow.base
		exp = factorPow.exp
	} else {
		base = factor
		exp = numOne
	}

	if p.base.Equals(base) {
		if p.exp.Equals(exp) {
			return p
		}
		if isNum(p.exp) && isNum(exp) {
			return newPow(p.base, numMin(p.exp, exp)).Collect(nil)
		}
		if isNum(p.exp) || isNum(exp) {
			return numOne
		}

		expANumbers, expAOthers := p.exp.asMul().(*Mul).partition()
		expBNumbers, expBOthers := exp.asMul().(*Mul).partition()

		if expAOthers.Equals(expBOthers) {
			coefficient := numMin(expANumbers.reduce(nil), expBNumbers.reduce(nil))
			mul := newMul(coefficient, flatten(expAOthers)).flatten()
			return newPow(base, mul).Collect(nil)
		}
	}

	return numOne
}

func (p *Pow) IsPositive() bool {
	guardStack()
	if p.base.IsPositive() {
		return true
	}
	exp := p.exp.Simplify(nil)
	return isInt(exp) && math.Mod(exp.evalJS(nil, nil).toNumber(), 2) == 0
}

func (p *Pow) AsPositiveFactor() Expr {
	guardStack()
	if p.self.IsPositive() {
		return p
	}
	exp := p.exp.Simplify(nil)
	if isInt(exp) {
		n := exp.evalJS(nil, nil).toNumber()
		if n > 2 {
			return newPow(p.base, newInt(n-1))
		} else if n < -2 {
			return newPow(p.base, newInt(n+1))
		}
	}
	return numOne
}

func powSqrt(arg Expr) Expr {
	return newPow(arg, numSqrt)
}

func powNthRoot(radicand, degree Expr) Expr {
	exp := mulFold(handleDivide(newInt(1), degree))
	return newPow(radicand, addHint(exp, "root"))
}
