package cas

import (
	"sort"
	"strings"
)

type seqExpr interface {
	Expr
	seqBase() *seq
	newSame(terms []Expr) seqExpr
	isSameType(e Expr) bool
	identity() Expr
	reduce(opts *Options) Expr
}

type seq struct {
	node
	terms    []Expr
	objTerms bool
}

func (s *seq) seqBase() *seq {
	return s
}

func (s *seq) seqSelf() seqExpr {
	return s.self.(seqExpr)
}

func concatTerms(head []Expr, tail ...Expr) []Expr {
	result := make([]Expr, 0, len(head)+len(tail))
	result = append(result, head...)
	result = append(result, tail...)
	return result
}

func (s *seq) requireArray(operation string) {
	if s.objTerms {
		throwTypeError("this.terms." + operation + " is not a function")
	}
}

func objectValuesOf(arg Expr) []Expr {
	if j, ok := arg.(*junk); ok {
		if j.kind == junkPrimitiveKind && j.value.kind == jsStringKind {
			var chars []Expr
			for _, unit := range j.value.str {
				chars = append(chars, junkString(string(unit)))
			}
			return chars
		}
		return nil
	}
	return arg.ownValues()
}

func constructSeq(build func(terms []Expr) seqExpr, args []Expr) Expr {
	if len(args) == 1 {
		broken := build(objectValuesOf(args[0]))
		broken.seqBase().objTerms = true
		return broken
	}
	return build(concatTerms(args))
}

func (s *seq) argList() []Expr {
	return s.terms
}

func (s *seq) ownValues() []Expr {
	values := []Expr{junkObjectValue}
	if s.ownHints != nil {
		values = append(values, junkObjectValue)
	}
	return values
}

func (s *seq) Normalize() Expr {
	guardStack()
	normalized := make([]Expr, len(s.terms))
	for i, term := range s.terms {
		pollTimeLimit()
		normalized[i] = term.Normalize()
	}
	keys := make([]string, len(normalized))
	order := make([]int, len(normalized))
	for i, term := range normalized {
		pollTimeLimit()
		keys[i] = term.Print()
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		pollTimeLimit()
		return jsStringLess(keys[order[i]], keys[order[j]])
	})
	sorted := make([]Expr, len(normalized))
	for i, position := range order {
		sorted[i] = normalized[position]
	}
	return s.seqSelf().newSame(sorted)
}

func (s *seq) Expand() Expr {
	guardStack()
	expanded := s.self.recurse(func(e Expr) Expr { return e.Expand() })
	return flatten(expanded)
}

func flatten(e Expr) Expr {
	sequence, ok := e.(seqExpr)
	if !ok {
		throwTypeError("flatten is not a function")
	}
	return sequence.seqBase().flatten()
}

func (s *seq) partition() (seqExpr, seqExpr) {
	var numbers, others []Expr
	for _, term := range s.terms {
		if isNum(term) {
			numbers = append(numbers, term)
		} else {
			others = append(others, term)
		}
	}
	self := s.seqSelf()
	return self.newSame(numbers), self.newSame(others)
}

func (s *seq) flatten() Expr {
	self := s.seqSelf()
	identity := self.identity()
	var terms []Expr
	for _, term := range s.terms {
		pollTimeLimit()
		if !term.Equals(identity) {
			terms = append(terms, term)
		}
	}
	if len(terms) == 0 {
		return identity
	}
	if len(terms) == 1 {
		return terms[0]
	}
	var same, others []Expr
	for _, term := range terms {
		if self.isSameType(term) {
			same = append(same, term)
		} else {
			others = append(others, term)
		}
	}
	flattened := concatTerms(others)
	for _, term := range same {
		inner := term.(seqExpr).seqBase()
		if inner.objTerms {
			flattened = append(flattened, junkObjectValue)
		} else {
			flattened = append(flattened, inner.terms...)
		}
	}
	return self.newSame(flattened)
}

func (s *seq) IsPositive() bool {
	guardStack()
	collected := make([]Expr, len(s.terms))
	for i, term := range s.terms {
		collected[i] = term.Collect(nil)
	}
	positive := true
	for _, term := range collected {
		if !term.IsPositive() {
			positive = false
		}
	}
	return positive
}

func jsSliceBounds(length, start, end int) (int, int) {
	if start < 0 {
		start += length
		if start < 0 {
			start = 0
		}
	} else if start > length {
		start = length
	}
	if end < 0 {
		end += length
		if end < 0 {
			end = 0
		}
	} else if end > length {
		end = length
	}
	if end < start {
		end = start
	}
	return start, end
}

func (s *seq) replaceIndex(index int, newTerms ...Expr) seqExpr {
	s.requireArray("slice")
	headStart, headEnd := jsSliceBounds(len(s.terms), 0, index)
	tailStart, tailEnd := jsSliceBounds(len(s.terms), index+1, len(s.terms))
	terms := concatTerms(s.terms[headStart:headEnd], newTerms...)
	terms = append(terms, s.terms[tailStart:tailEnd]...)
	return s.seqSelf().newSame(terms)
}

func indexOfTerm(terms []Expr, target Expr) int {
	for i, term := range terms {
		if term == target {
			return i
		}
	}
	return -1
}

func (s *seq) replaceTerm(oldTerm Expr, newTerms ...Expr) seqExpr {
	index := -1
	if !s.objTerms {
		index = indexOfTerm(s.terms, oldTerm)
	}
	return s.replaceIndex(index, newTerms...)
}

func (s *seq) GetDenominator() Expr {
	guardStack()
	denominators := make([]Expr, len(s.terms))
	for i, term := range s.terms {
		denominators[i] = term.GetDenominator()
	}
	return newMulList(denominators).flatten()
}

type Add struct {
	seq
}

func newAddList(terms []Expr) *Add {
	add := &Add{}
	add.terms = terms
	add.self = add
	return add
}

func newAdd(terms ...Expr) *Add {
	return newAddList(terms)
}

func (a *Add) typeName() string {
	return "Add"
}

func (a *Add) construct(args []Expr) Expr {
	return constructSeq(func(terms []Expr) seqExpr { return newAddList(terms) }, args)
}

func (a *Add) newSame(terms []Expr) seqExpr {
	return newAddList(terms)
}

func (a *Add) isSameType(e Expr) bool {
	return isAdd(e)
}

func (a *Add) identity() Expr {
	return numZero
}

func (a *Add) evalJS(vars jsVars, opts *ParseOptions) jsValue {
	pollTimeLimit()
	memo := jsNum(0)
	for _, term := range a.terms {
		memo = jsAdd(memo, term.evalJS(vars, opts))
	}
	return memo
}

func (a *Add) Codegen() string {
	parts := make([]string, len(a.terms))
	for i, term := range a.terms {
		parts[i] = "(" + term.Codegen() + ")"
	}
	joined := strings.Join(parts, " + ")
	if joined == "" {
		return "0"
	}
	return joined
}

func (a *Add) Print() string {
	parts := make([]string, len(a.terms))
	for i, term := range a.terms {
		parts[i] = term.Print()
	}
	return strings.Join(parts, "+")
}

func (a *Add) Tex() string {
	tex := ""
	for _, term := range a.terms {
		if tex == "" || term.isSubtract() {
			tex += term.Tex()
		} else {
			tex += "+" + term.Tex()
		}
	}
	return tex
}

type exprPair struct {
	first  Expr
	second Expr
}

func (a *Add) Collect(opts *Options) Expr {
	guardStack()
	terms := make([]Expr, len(a.terms))
	for i, term := range a.terms {
		terms[i] = term.Collect(opts)
	}

	var pairs []exprPair
	for _, term := range terms {
		if mul, ok := term.(*Mul); ok {
			numbers, others := mul.partition()
			expr := flatten(others)
			coefficient := numbers.reduce(opts)
			pairs = append(pairs, exprPair{expr, coefficient})
		} else if isNum(term) {
			pairs = append(pairs, exprPair{numOne, term})
		} else {
			pairs = append(pairs, exprPair{term, numOne})
		}
	}

	groups := groupByKey(pairs, func(pair exprPair) string {
		return pair.first.Normalize().Print()
	})

	var collected []Expr
	for _, group := range groups {
		expr := group.items[0].first
		coefficients := make([]Expr, len(group.items))
		for i, pair := range group.items {
			coefficients[i] = pair.second
		}
		coefficient := newAddList(coefficients).reduce(opts)
		collected = append(collected, newMul(coefficient, expr).Collect(opts))
	}

	return newAddList(collected).flatten()
}

func (a *Add) Factor(opts *Options) Expr {
	guardStack()
	keepNegative := opts != nil && opts.KeepNegative

	terms := make([]Expr, len(a.terms))
	for i, term := range a.terms {
		terms[i] = term.Collect(nil)
	}

	var first Expr = junkUndefinedValue
	if len(terms) > 0 {
		first = terms[0]
	}
	firstMul, aliased := first.(*Mul)
	var factors []Expr
	if aliased {
		factors = firstMul.terms
	} else {
		factors = []Expr{first}
	}

	var rest []Expr
	if !a.objTerms && len(a.terms) > 1 {
		rest = a.terms[1:]
	}
	for _, term := range rest {
		mapped := make([]Expr, len(factors))
		for i, factor := range factors {
			mapped[i] = term.FindGCD(factor)
		}
		factors = mapped
		aliased = false
	}

	if !keepNegative && a.self.IsNegative() {
		factors = concatTerms(factors, numNeg)
		if aliased {
			firstMul.terms = factors
		}
	}

	common := newMulList(factors).flatten().Collect(nil)

	remainder := make([]Expr, len(terms))
	for i, term := range terms {
		remainder[i] = handleDivide(term, common).Simplify(nil)
	}

	return mulCreateOrAppend(common, newAddList(remainder).flatten()).flatten()
}

func (a *Add) reduce(opts *Options) Expr {
	var memo Expr = numZero
	for _, term := range a.terms {
		memo = asNumExpr(memo).add(term, opts)
	}
	return memo
}

func (a *Add) needsExplicitMul() bool {
	return false
}

func (a *Add) IsNegative() bool {
	guardStack()
	collected := make([]Expr, len(a.terms))
	for i, term := range a.terms {
		collected[i] = term.Collect(nil)
	}
	negative := true
	for _, term := range collected {
		if !term.IsNegative() {
			negative = false
		}
	}
	return negative
}

func (a *Add) Negate() Expr {
	guardStack()
	negated := make([]Expr, len(a.terms))
	for i, term := range a.terms {
		negated[i] = term.Negate()
	}
	return newAddList(negated)
}

func addCreateOrAppend(left, right Expr) *Add {
	if add, ok := left.(*Add); ok {
		add.requireArray("concat")
		return newAddList(concatTerms(add.terms, right))
	}
	return newAdd(left, right)
}
