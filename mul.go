package cas

import (
	"sort"
	"strings"
)

type Mul struct {
	seq
}

func newMulList(terms []Expr) *Mul {
	mul := &Mul{}
	mul.terms = terms
	mul.self = mul
	return mul
}

func newMul(terms ...Expr) *Mul {
	return newMulList(terms)
}

func (m *Mul) typeName() string {
	return "Mul"
}

func (m *Mul) construct(args []Expr) Expr {
	return constructSeq(func(terms []Expr) seqExpr { return newMulList(terms) }, args)
}

func (m *Mul) newSame(terms []Expr) seqExpr {
	return newMulList(terms)
}

func (m *Mul) isSameType(e Expr) bool {
	return isMul(e)
}

func (m *Mul) identity() Expr {
	return numOne
}

func (m *Mul) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	pollTimeLimit()
	memo := 1.0
	for _, term := range m.terms {
		memo = memo * term.evalJS(vars, opts).toNumber()
	}
	return jsNum(memo)
}

func (m *Mul) Codegen() string {
	parts := make([]string, len(m.terms))
	for i, term := range m.terms {
		parts[i] = "(" + term.Codegen() + ")"
	}
	joined := strings.Join(parts, " * ")
	if joined == "" {
		return "0"
	}
	return joined
}

func (m *Mul) Print() string {
	parts := make([]string, len(m.terms))
	for i, term := range m.terms {
		if isAdd(term) {
			parts[i] = "(" + term.Print() + ")"
		} else {
			parts[i] = term.Print()
		}
	}
	return strings.Join(parts, "*")
}

func (m *Mul) GetUnits() []UnitPower {
	units := []UnitPower{}
	for _, term := range m.terms {
		units = append(units, term.GetUnits()...)
	}
	sort.SliceStable(units, func(i, j int) bool {
		return jsStringLess(units[j].Unit, units[i].Unit)
	})
	return units
}

func (m *Mul) Tex() string {
	const cdot = " \\cdot "

	var inverses, numbers, others []Expr
	for _, term := range m.terms {
		if term.isDivide() {
			inverses = append(inverses, term)
		} else if isNum(term) {
			numbers = append(numbers, term)
		} else {
			others = append(others, term)
		}
	}

	negatives := ""

	for i, number := range numbers {
		isFraction := isRational(number) && !isInt(number)
		if isFraction && len(others) > 0 && len(inverses) > 0 {
			newTerms := concatTerms(numbers[:i], numbers[i+1:]...)
			newTerms = append(newTerms, inverses...)
			newTerms = append(newTerms, others...)
			return number.Tex() + newMulList(newTerms).Tex()
		}
	}

	var keptNumbers []Expr
	for _, term := range numbers {
		hasDenominator := isRational(term) && !isInt(term)
		shouldPushDown := !term.hints().fraction || len(inverses) > 0
		if hasDenominator && shouldPushDown {
			rational := term.(*Rational)
			inverses = append(inverses, newPow(newIntValue(rational.d), numDiv))
			number := newIntValue(rational.n)
			number.ownHints = term.hints()
			if term.hints().any() {
				keptNumbers = append(keptNumbers, number)
			}
		} else {
			keptNumbers = append(keptNumbers, term)
		}
	}
	numbers = keptNumbers

	var numerator string
	if len(numbers) == 0 && len(others) == 1 {
		numerator = others[0].Tex()
	} else {
		tex := ""
		separator := func() string {
			if tex != "" {
				return cdot
			}
			return ""
		}
		for _, term := range numbers {
			termHints := term.hints()
			if termHints.subtract && termHints.entered {
				negatives += "-"
				tex += separator() + term.abs().Tex()
			} else if isInt(term) && numberN(term).strictEqualsNumber(-1) && (termHints.negate || termHints.subtract) {
				negatives += "-"
			} else {
				tex += separator() + term.Tex()
			}
		}
		for _, term := range others {
			if term.needsExplicitMul() {
				tex += separator() + term.Tex()
			} else if isAdd(term) {
				tex += "(" + term.Tex() + ")"
			} else {
				tex += term.Tex()
			}
		}
		if tex != "" {
			numerator = tex
		} else {
			numerator = "1"
		}
	}

	if len(inverses) == 0 {
		return negatives + numerator
	}
	denominators := make([]Expr, len(inverses))
	for i, inverse := range inverses {
		pow, ok := inverse.(*Pow)
		if !ok {
			throwTypeError("asDivide is not a function")
		}
		denominators[i] = pow.asDivide()
	}
	denominator := newMulList(denominators).flatten().Tex()
	return negatives + "\\frac{" + numerator + "}{" + denominator + "}"
}

func (m *Mul) Strip() Expr {
	guardStack()
	terms := make([]Expr, len(m.terms))
	for i, term := range m.terms {
		if isNum(term) {
			terms[i] = term.abs()
		} else {
			terms[i] = term.Strip()
		}
	}
	return newMulList(terms).flatten()
}

func (m *Mul) Expand() Expr {
	guardStack()
	isInverse := func(term Expr) bool {
		pow, ok := term.(*Pow)
		return ok && pow.exp.IsNegative()
	}
	isInverseAdd := func(term Expr) bool {
		return isInverse(term) && isAdd(term.(*Pow).base)
	}

	mul := flatten(m.self.recurse(func(e Expr) Expr { return e.Expand() }))
	mulTerms, _ := seqTerms(mul)

	hasAdd := false
	for _, term := range mulTerms {
		if isAdd(term) {
			hasAdd = true
			break
		}
	}
	hasInverseAdd := false
	for _, term := range mulTerms {
		if isInverseAdd(term) {
			hasInverseAdd = true
			break
		}
	}

	if !(hasAdd || hasInverseAdd) {
		return mul
	}

	var normals, inverses []Expr
	for _, term := range mulTerms {
		if isInverse(term) {
			inverses = append(inverses, term)
		} else {
			normals = append(normals, term)
		}
	}

	if hasAdd {
		var adds, others []Expr
		for _, term := range normals {
			if isAdd(term) {
				adds = append(adds, term)
			} else {
				others = append(others, term)
			}
		}

		expanded := [][]Expr{{}}
		for _, add := range adds {
			var next [][]Expr
			for _, array := range expanded {
				pollTimeLimit()
				for _, term := range add.(*Add).terms {
					next = append(next, concatTerms(array, term))
				}
			}
			expanded = next
		}

		muls := make([]Expr, len(expanded))
		for i, array := range expanded {
			pollTimeLimit()
			muls[i] = newMulList(concatTerms(others, array...)).flatten()
		}

		normals = []Expr{newAddList(muls)}
	}

	if hasInverseAdd {
		denominators := make([]Expr, len(inverses))
		for i, inverse := range inverses {
			denominators[i] = inverse.GetDenominator()
		}
		denominator := newMulList(denominators).flatten()
		inverses = []Expr{newPow(denominator.Expand(), numDiv)}
	}

	return newMulList(concatTerms(normals, inverses...)).flatten()
}

func (m *Mul) Factor(opts *Options) Expr {
	guardStack()
	factored := flatten(m.self.recurse(func(e Expr) Expr { return e.Factor(opts) }))
	factoredMul, ok := factored.(*Mul)
	if !ok {
		return factored
	}

	var rest []Expr
	numerator, denominator := 1.0, 1.0
	for _, term := range factoredMul.terms {
		if isRational(term) {
			numerator = numerator * numberN(term).toNumber()
			denominator = denominator * numberD(term).toNumber()
		} else {
			rest = append(rest, term)
		}
	}

	var rational Expr
	if denominator == 1 {
		rational = newInt(numerator)
	} else {
		rational = newRational(numerator, denominator)
	}

	return newMulList(concatTerms(rest, rational)).flatten()
}

func (m *Mul) Collect(opts *Options) Expr {
	guardStack()
	recursed, ok := m.self.recurse(func(e Expr) Expr { return e.Collect(opts) }).(seqExpr)
	if !ok {
		throwTypeError("partition is not a function")
	}
	numbers, rest := recursed.seqBase().partition()
	number := numbers.reduce(opts)

	if number.evalJS(nil, nil).strictEqualsNumber(0) {
		return numZero
	}

	others := flatten(rest)

	othersMul, ok := others.(*Mul)
	if !ok {
		return newMul(number, others).flatten()
	}

	var pairs []exprPair
	for _, term := range othersMul.terms {
		if pow, isPower := term.(*Pow); isPower {
			pairs = append(pairs, exprPair{pow.base, pow.exp})
		} else {
			pairs = append(pairs, exprPair{term, numOne})
		}
	}

	groups := groupByKey(pairs, func(pair exprPair) string {
		return pair.first.Normalize().Print()
	})

	var summed []exprPair
	for _, group := range groups {
		base := group.items[0].first
		exponents := make([]Expr, len(group.items))
		for i, pair := range group.items {
			exponents[i] = pair.second
		}
		exp := newAddList(exponents).Collect(opts)
		if isNum(exp) && exp.evalJS(nil, nil).strictEqualsNumber(0) {
			continue
		}
		summed = append(summed, exprPair{base, exp})
	}

	var trigs, logs, exprs []exprPair
	for _, pair := range summed {
		if trig, isTrigonometric := pair.first.(*Trig); isTrigonometric && trig.isBasic() {
			trigs = append(trigs, pair)
		} else if isLog(pair.first) {
			logs = append(logs, pair)
		} else {
			exprs = append(exprs, pair)
		}
	}

	if len(trigs) > 1 {
		byArg := groupByKey(trigs, func(pair exprPair) string {
			return pair.first.(*Trig).arg.Normalize().Print()
		})

		trigs = nil
		for _, group := range byArg {
			arg := group.items[0].first.(*Trig).arg

			var sinExp, cosExp Expr = numZero, numZero
			for _, pair := range group.items {
				if pair.first.(*Trig).kind == "sin" {
					sinExp = pair.second
				} else {
					cosExp = pair.second
				}
			}

			if handleNegative(sinExp, "").Collect(opts).Equals(cosExp) {
				if cosExp.IsNegative() {
					trigs = append(trigs, exprPair{newTrig("tan", arg), sinExp})
				} else {
					trigs = append(trigs, exprPair{newTrig("cot", arg), cosExp})
				}
			} else {
				trigs = append(trigs, exprPair{newTrig("sin", arg), sinExp})
				trigs = append(trigs, exprPair{newTrig("cos", arg), cosExp})
			}
		}
	}

	if len(logs) > 1 {
		byBase := groupByKey(logs, func(pair exprPair) string {
			return pair.first.(*Log).base.Normalize().Print()
		})

		logs = nil
		for _, group := range byBase {
			items := group.items
			if len(items) == 2 && handleNegative(items[0].second, "").Collect(opts).Equals(items[1].second) {
				firstLog := items[0].first.(*Log)
				secondLog := items[1].first.(*Log)
				if items[0].second.IsNegative() {
					logs = append(logs, exprPair{newLog(firstLog.power, secondLog.power), items[1].second})
				} else {
					logs = append(logs, exprPair{newLog(secondLog.power, firstLog.power), items[0].second})
				}
			} else {
				logs = append(logs, items...)
			}
		}
	}

	collected := []Expr{number}
	for _, group := range [][]exprPair{trigs, logs, exprs} {
		for _, pair := range group {
			collected = append(collected, newPow(pair.first, pair.second).Collect(opts))
		}
	}

	return newMulList(collected).flatten()
}

func (m *Mul) isSubtract() bool {
	for _, term := range m.terms {
		if isNum(term) && term.hints().subtract {
			return true
		}
	}
	return false
}

func (m *Mul) factorIn(hint string) Expr {
	numbersSeq, _ := m.partition()
	numbers := numbersSeq.seqBase().terms
	fold := len(numbers) > 0
	for _, number := range numbers {
		if !(numberN(number).toNumber() > 0) {
			fold = false
			break
		}
	}

	if fold {
		first := numbers[0]
		negated := first.Negate()
		negated.core().ownHints = first.hints()
		return m.replaceTerm(first, addHint(negated, hint))
	}
	return newMulList(concatTerms([]Expr{negativeOne(hint)}, m.termsForConcat()...))
}

func (s *seq) termsForConcat() []Expr {
	if s.objTerms {
		return []Expr{junkObjectValue}
	}
	return s.terms
}

func (m *Mul) factorOut() Expr {
	factored := false
	var terms []Expr
	for _, term := range m.terms {
		if !factored && isNum(term) && term.hints().divide {
			factored = true
			if !numberN(term).strictEqualsNumber(-1) {
				terms = append(terms, term.Negate())
			}
		} else if !isJunkUndefined(term) {
			terms = append(terms, term)
		}
	}

	if len(terms) == 1 {
		return terms[0]
	}
	return newMulList(terms)
}

func (m *Mul) reduce(opts *Options) Expr {
	var memo Expr = numOne
	for _, term := range m.terms {
		memo = asNumExpr(memo).mul(term, opts)
	}
	return memo
}

func (m *Mul) FindGCD(factor Expr) Expr {
	guardStack()
	gcds := make([]Expr, len(m.terms))
	for i, term := range m.terms {
		gcds[i] = term.FindGCD(factor)
	}
	return newMulList(gcds).flatten()
}

func (m *Mul) asMul() Expr {
	return m
}

func (m *Mul) AsPositiveFactor() Expr {
	guardStack()
	if m.self.IsPositive() {
		return m
	}
	collectedTerms, _ := seqTerms(m.self.Collect(nil))
	terms := make([]Expr, len(collectedTerms))
	for i, term := range collectedTerms {
		terms[i] = term.AsPositiveFactor()
	}
	return newMulList(terms).flatten()
}

func (m *Mul) IsNegative() bool {
	guardStack()
	collectedTerms, _ := seqTerms(m.self.Collect(nil))
	negative := false
	for _, term := range collectedTerms {
		if term.IsNegative() {
			negative = true
		}
	}
	return negative
}

func (m *Mul) needsExplicitMul() bool {
	if m.objTerms || len(m.terms) == 0 {
		throwTypeError("Cannot read properties of undefined (reading 'needsExplicitMul')")
	}
	return m.terms[0].needsExplicitMul()
}

func (m *Mul) Negate() Expr {
	guardStack()
	for _, term := range m.terms {
		if isNum(term) {
			return m.replaceTerm(term, term.Negate())
		}
	}
	return newMulList(concatTerms([]Expr{numNeg}, m.termsForConcat()...))
}

func mulCreateOrAppend(left, right Expr) *Mul {
	if mul, ok := left.(*Mul); ok {
		mul.requireArray("concat")
		return newMulList(concatTerms(mul.terms, right))
	}
	return newMul(left, right)
}

func handleNegative(expr Expr, hint string) Expr {
	if isNum(expr) && numberN(expr).toNumber() > 0 {
		negated := expr.Negate()
		negated.core().ownHints = expr.hints()
		return addHint(negated, hint)
	}
	if mul, ok := expr.(*Mul); ok {
		return mul.factorIn(hint)
	}
	return newMul(negativeOne(hint), expr)
}

func handleDivide(left, right Expr) Expr {
	if rightMul, ok := right.(*Mul); ok {
		var firstTerm Expr = junkUndefinedValue
		var restTerms []Expr
		if !rightMul.objTerms && len(rightMul.terms) > 0 {
			firstTerm = rightMul.terms[0]
			restTerms = concatTerms(rightMul.terms[1:])
		}
		first := handleDivide(left, firstTerm)
		rest := newMulList(restTerms).flatten()
		return handleDivide(first, rest)
	}

	leftMul, leftIsMul := left.(*Mul)

	if isInt(right) && leftIsMul {
		hasInt := false
		for _, term := range leftMul.terms {
			if isInt(term) {
				hasInt = true
				break
			}
		}
		if hasInt {
			leftMul.requireArray("slice")
			var num Expr
			lastIndex := len(leftMul.terms) - 1
			for i := lastIndex; i >= 0; i-- {
				if isRational(leftMul.terms[i]) {
					num = leftMul.terms[i]
					break
				}
			}

			if !isInt(num) {
				fraction := addHint(newRationalValue(jsNum(1), numberN(right)), "fraction")
				return newMulList(concatTerms(leftMul.terms, fraction))
			}

			rational := newRationalValue(numberN(num), numberN(right))
			rational.ownHints = num.hints()
			var replacement Expr = rational
			if num == leftMul.terms[lastIndex] {
				replacement = addHint(rational, "fraction")
			}

			if numberN(num).toNumber() < 0 && numberN(right).toNumber() < 0 {
				mutated := replacement.(*Rational)
				mutated.d = jsNum(-mutated.d.toNumber())
				return leftMul.replaceTerm(num, numNeg, replacement)
			}
			return leftMul.replaceTerm(num, replacement)
		}
	}

	divide := func(a, b Expr) []Expr {
		if isInt(b) {
			if isInt(a) {
				an, bn := numberN(a), numberN(b)
				if an.toNumber() < 0 && bn.toNumber() < 0 {
					return []Expr{numNeg, addHint(newRationalValue(an, jsNum(-bn.toNumber())), "fraction")}
				}
				return []Expr{addHint(newRationalValue(an, bn), "fraction")}
			}
			divisor := b.evalJS(nil, nil).toNumber()
			inverse := newRational(1, divisor)
			if divisor < 0 {
				return []Expr{a, addHint(inverse, "negate")}
			}
			return []Expr{a, inverse}
		}

		if trig, ok := b.(*Trig); ok && trig.exp != nil {
			exp := trig.exp
			trig.exp = nil
			b = newPow(trig, exp)
		}

		var pow Expr
		if power, ok := b.(*Pow); ok {
			pow = newPow(power.base, handleNegative(power.exp, "divide"))
		} else {
			pow = newPow(b, numDiv)
		}

		if isInt(a) && numberN(a).strictEqualsNumber(1) {
			return []Expr{pow}
		}
		return []Expr{a, pow}
	}

	if leftIsMul {
		var last Expr = junkUndefinedValue
		var initial []Expr
		if !leftMul.objTerms && len(leftMul.terms) > 0 {
			last = leftMul.terms[len(leftMul.terms)-1]
			initial = leftMul.terms[:len(leftMul.terms)-1]
		}
		divided := divide(last, right)
		return newMulList(concatTerms(initial, divided...))
	}
	divided := divide(left, right)
	return newMulList(divided).flatten()
}

func mulFold(expr Expr) Expr {
	mul, ok := expr.(*Mul)
	if !ok {
		return expr
	}

	terms := mul.terms
	if mul.objTerms {
		terms = nil
	}

	var trigLog Expr
	index := -1
	for i := 0; i < len(terms)-1; i++ {
		term := terms[i]
		if (isTrig(term) || isLog(term)) && term.hints().open {
			trigLog = term
			index = i
			break
		}
	}

	if trigLog != nil {
		last := terms[len(terms)-1]
		if trigLog.hints().parens || last.hints().parens || has(last, isTrig) || has(last, isLog) {
			trigLog.core().ownHints.open = false
		} else {
			var newTrigLog Expr
			if trig, isTrigonometric := trigLog.(*Trig); isTrigonometric {
				newTrigLog = trigCreate(trig.kind, trig.exp, mulFold(mulCreateOrAppend(trig.arg, last)))
			} else {
				logarithm := trigLog.(*Log)
				newTrigLog = logCreate(logarithm.base, mulFold(mulCreateOrAppend(logarithm.power, last)))
			}

			if index == 0 {
				return newTrigLog
			}
			return mulFold(newMulList(concatTerms(terms[:index], newTrigLog)))
		}
	}

	numbersSeq, _ := mul.partition()
	numbers := numbersSeq.seqBase().terms

	isPos := func(e Expr) bool {
		return propertyN(e).toNumber() > 0
	}
	isNeg := func(e Expr) bool {
		return propertyN(e).strictEqualsNumber(-1) && e.hints().negate
	}

	if len(numbers) > 1 {
		someNeg, somePos, everyPosOrNeg := false, false, true
		for _, number := range numbers {
			if isNeg(number) {
				someNeg = true
			}
		}
		for _, number := range numbers {
			if isPos(number) {
				somePos = true
			}
		}
		for _, number := range numbers {
			if !(isPos(number) || isNeg(number)) {
				everyPosOrNeg = false
			}
		}

		if someNeg && somePos && everyPosOrNeg {
			firstNeg, firstNum := -1, -1
			for i, term := range mul.terms {
				if firstNeg < 0 && isNeg(term) {
					firstNeg = i
				}
				if firstNum < 0 && isPos(term) {
					firstNum = i
				}
			}

			if firstNeg < firstNum {
				replaced := mul.replaceIndex(firstNum, mul.terms[firstNum].Negate())
				return replaced.seqBase().replaceIndex(firstNeg)
			}
		}
	}

	return expr
}
