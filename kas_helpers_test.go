package cas

import (
	"math"
	"reflect"
	"testing"
)

func mustParse(t *testing.T, input string, opts *ParseOptions) Expr {
	t.Helper()
	expr, err := Parse(input, opts)
	if err != nil {
		t.Fatalf("parse %q failed: %v", input, err)
	}
	return expr
}

func guard(t *testing.T, label string, action func()) {
	t.Helper()
	if err := Try(action); err != nil {
		t.Errorf("%s: unexpected error: %v", label, err)
	}
}

func closeEnough(actual, expected string, maxDifference float64) bool {
	if actual == expected {
		return true
	}
	return math.Abs(jsStringToNumber(actual)-jsStringToNumber(expected)) <= maxDifference
}

func checkPrint(t *testing.T, input, expected string, opts *ParseOptions) {
	t.Helper()
	guard(t, input, func() {
		actual := mustParse(t, input, opts).Print()
		if !closeEnough(actual, expected, 1e-9) {
			t.Errorf("%q parses as %q, want %q", input, actual, expected)
		}
	})
}

func checkRepr(t *testing.T, input, expected string, opts *ParseOptions) {
	t.Helper()
	guard(t, input, func() {
		if actual := mustParse(t, input, opts).Repr(); actual != expected {
			t.Errorf("%q parses as %q, want %q", input, actual, expected)
		}
	})
}

func checkTex(t *testing.T, input, expected string, opts *ParseOptions) {
	t.Helper()
	guard(t, input, func() {
		if actual := mustParse(t, input, opts).Tex(); actual != expected {
			t.Errorf("%q renders as %q, want %q", input, actual, expected)
		}
	})
}

func checkTexOpt(t *testing.T, input, expected string, flags ...string) {
	t.Helper()
	options := &TexOptions{}
	for _, flag := range flags {
		switch flag {
		case "display":
			options.Display = true
		case "dynamic":
			options.Dynamic = true
		case "times":
			options.Times = true
		}
	}
	guard(t, input, func() {
		if actual := mustParse(t, input, nil).AsTex(options); actual != expected {
			t.Errorf("%q renders with options as %q, want %q", input, actual, expected)
		}
	})
}

func checkVal(t *testing.T, input string, expected float64, vars Vars, functions []string) {
	t.Helper()
	if vars == nil {
		vars = Vars{}
	}
	opts := &ParseOptions{Functions: functions}
	guard(t, input, func() {
		if actual := mustParse(t, input, opts).Eval(vars, opts); actual != expected {
			t.Errorf("%q evaluates as %v, want %v", input, actual, expected)
		}
	})
}

func checkCompile(t *testing.T, input string, expected float64, vars Vars, functions []string) {
	t.Helper()
	if vars == nil {
		vars = Vars{}
	}
	guard(t, input, func() {
		expr := mustParse(t, input, &ParseOptions{Functions: functions})
		result := expr.Compile()(vars)
		if !(math.Abs(result-expected) < 1e-9) {
			t.Errorf("%q should evaluate to %v, was %v; by func: %s", input, expected, result, expr.Codegen())
		}
	})
}

func checkSame(t *testing.T, input, reference, verb string, actual func(Expr) string, expected func(Expr) string) {
	t.Helper()
	guard(t, input, func() {
		got := actual(mustParse(t, input, nil))
		want := expected(mustParse(t, reference, nil))
		if got != want {
			t.Errorf("%q %s %q: got %q, want %q", input, verb, reference, got, want)
		}
	})
}

func normalizedPrint(e Expr) string {
	return e.Normalize().Print()
}

func normalizedRepr(e Expr) string {
	return e.Normalize().Repr()
}

func checkNorm(t *testing.T, input, reference string) {
	t.Helper()
	checkSame(t, input, reference, "is the same as", normalizedPrint, normalizedPrint)
}

func checkStripNorm(t *testing.T, input, reference string) {
	t.Helper()
	stripped := func(e Expr) string { return e.Strip().Normalize().Print() }
	checkSame(t, input, reference, "is the same as", stripped, stripped)
}

func checkAsExpr(t *testing.T, input, reference string) {
	t.Helper()
	checkSame(t, input, reference, "as an expression is", func(e Expr) string {
		equation, ok := e.(*Eq)
		if !ok {
			t.Fatalf("%q is not an equation", input)
		}
		return equation.AsExpr(false).Simplify(nil).Normalize().Print()
	}, normalizedPrint)
}

var compareFunctions = &ParseOptions{Functions: []string{"f", "g", "h"}}

func compareParsed(t *testing.T, opts *CompareOptions, input, reference string) bool {
	t.Helper()
	actual := mustParse(t, input, compareFunctions)
	expected := mustParse(t, reference, compareFunctions)
	seedRandom(input + "\x00" + reference)
	defer SetRandomSource(nil)
	result, err := Compare(actual, expected, opts)
	if err != nil {
		t.Fatalf("compare %q with %q failed: %v", input, reference, err)
	}
	return result.Equal
}

func checkCompare(t *testing.T, opts *CompareOptions, input, reference string, expected bool) {
	t.Helper()
	if actual := compareParsed(t, opts, input, reference); actual != expected {
		t.Errorf("compare(%q, %q) = %v, want %v", input, reference, actual, expected)
	}
}

func checkCompareReference(t *testing.T, opts *CompareOptions, input, reference string, upstreamExpectation, referenceResult bool) {
	t.Helper()
	if upstreamExpectation == referenceResult {
		t.Fatalf("reference check for %q and %q does not diverge from upstream", input, reference)
	}
	if actual := compareParsed(t, opts, input, reference); actual != referenceResult {
		t.Errorf("compare(%q, %q) = %v, reference KAS returns %v", input, reference, actual, referenceResult)
	}
}

func checkFindGCD(t *testing.T, a, b, reference string) {
	t.Helper()
	guard(t, a, func() {
		actual := mustParse(t, a, nil).FindGCD(mustParse(t, b, nil)).Repr()
		expected := mustParse(t, reference, nil).Repr()
		if actual != expected {
			t.Errorf("(%s).findGCD(%s) = %s, want %s", a, b, actual, expected)
		}
	})
}

func checkFactor(t *testing.T, input, reference string) {
	t.Helper()
	checkSame(t, input, reference, "factors as", func(e Expr) string {
		return e.Factor(nil).Normalize().Repr()
	}, normalizedRepr)
}

func checkExpand(t *testing.T, input, reference string) {
	t.Helper()
	checkSame(t, input, reference, "expands as", func(e Expr) string {
		return e.Expand().Normalize().Print()
	}, normalizedPrint)
}

func checkDirect(t *testing.T, input, expected, verb string, actual func(Expr) string) {
	t.Helper()
	guard(t, input, func() {
		if got := actual(mustParse(t, input, nil)); got != expected {
			t.Errorf("%q %s %q, want %q", input, verb, got, expected)
		}
	})
}

func checkExpandRepr(t *testing.T, input, expected string) {
	t.Helper()
	checkDirect(t, input, expected, "expands as", func(e Expr) string { return e.Expand().Repr() })
}

func checkExpandTex(t *testing.T, input, expected string) {
	t.Helper()
	checkDirect(t, input, expected, "expands and is rendered as", func(e Expr) string { return e.Expand().Tex() })
}

func checkCollect(t *testing.T, input, reference string) {
	t.Helper()
	checkSame(t, input, reference, "collects as", func(e Expr) string {
		return e.Collect(nil).Normalize().Print()
	}, normalizedPrint)
}

func checkCollectRepr(t *testing.T, input, expected string) {
	t.Helper()
	checkDirect(t, input, expected, "collects as", func(e Expr) string { return e.Collect(nil).Repr() })
}

func checkCollectTex(t *testing.T, input, expected string) {
	t.Helper()
	checkDirect(t, input, expected, "collects and is rendered as", func(e Expr) string { return e.Collect(nil).Tex() })
}

func checkSimplify(t *testing.T, input, reference string) {
	t.Helper()
	checkSame(t, input, reference, "simplifies as", func(e Expr) string {
		return e.Simplify(nil).Normalize().Print()
	}, normalizedPrint)
}

func checkIsSimplified(t *testing.T, input string, expected bool, opts *ParseOptions) {
	t.Helper()
	guard(t, input, func() {
		if actual := mustParse(t, input, opts).IsSimplified(); actual != expected {
			t.Errorf("%q isSimplified = %v, want %v", input, actual, expected)
		}
	})
}

func checkHasConsts(t *testing.T, input string, expected []string, opts *ParseOptions) {
	t.Helper()
	guard(t, input, func() {
		actual := mustParse(t, input, opts).GetConsts()
		if expected == nil {
			expected = []string{}
		}
		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("%q consts = %v, want %v", input, actual, expected)
		}
	})
}

const randomSeedSalt = 0

func seedRandom(key string) {
	SetRandomSource(mulberry32(goldenHash(key) ^ randomSeedSalt))
}
