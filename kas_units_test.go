package cas

import (
	"math"
	"testing"
)

func compareEqual(t *testing.T, x, y Expr) bool {
	t.Helper()
	seedRandom(x.Repr() + "\x00" + y.Repr())
	defer SetRandomSource(nil)
	result, err := Compare(x, y, nil)
	if err != nil {
		t.Fatalf("compare failed: %v", err)
	}
	return result.Equal
}

func unitEq(t *testing.T, x, y Expr, message string) {
	t.Helper()
	guard(t, message, func() {
		if !compareEqual(t, x.Simplify(nil), y.Simplify(nil)) {
			t.Errorf("expected equal: %s", message)
		}
	})
}

func unitNeq(t *testing.T, x, y Expr, message string) {
	t.Helper()
	guard(t, message, func() {
		if compareEqual(t, x.Simplify(nil), y.Simplify(nil)) {
			t.Errorf("expected not equal: %s", message)
		}
	})
}

func mustUnitParse(t *testing.T, input string) *UnitParseResult {
	t.Helper()
	result, err := UnitParse(input)
	if err != nil {
		t.Fatalf("unit parse %q failed: %v", input, err)
	}
	return result
}

func parseEq(t *testing.T, x, y, message string) {
	t.Helper()
	unitEq(t, mustUnitParse(t, x).Expr, mustUnitParse(t, y).Expr, message)
}

func parseNeq(t *testing.T, x, y, message string) {
	t.Helper()
	unitNeq(t, mustUnitParse(t, x).Expr, mustUnitParse(t, y).Expr, message)
}

func jsRound(x float64) float64 {
	return math.Floor(x + 0.5)
}

func solveUnitVariable(t *testing.T, original, newUnit string, expected Expr) {
	t.Helper()
	guard(t, original, func() {
		originalParsed := mustUnitParse(t, original).Expr
		newUnitParsed := mustUnitParse(t, newUnit).Unit
		x := NewVar("x", nil)
		equality := NewEq(originalParsed, "=", NewMul(x, newUnitParsed))
		answer := equality.SolveLinearEquationForVariable(x)
		got := jsRound(answer.Eval(nil, nil))
		want := jsRound(expected.Eval(nil, nil))
		if got != want {
			t.Errorf("%s = [%s] %s: got %v", original, expected.Print(), newUnit, got)
		}
	})
}

func formEq(t *testing.T, x, y string) bool {
	t.Helper()
	return compareEqual(t, mustUnitParse(t, x).Unit, mustUnitParse(t, y).Unit)
}

func parseMagnitude(t *testing.T, input string, expected float64) {
	t.Helper()
	parsed := jsStringToNumber(mustUnitParse(t, input).Coefficient)
	if parsed == 0 || math.IsNaN(parsed) {
		t.Errorf("%q has a falsy magnitude %v", input, parsed)
	}
	if parsed != expected {
		t.Errorf("%q has magnitude %v, want %v", input, parsed, expected)
	}
}

func TestKASUnitsSimplifyExpressionsWithUnits(t *testing.T) {
	unitEq(
		t,
		NewMul(NewRational(1, 100), NewUnit("cup")),
		NewMul(NewRational(1, 400), NewUnit("qt")),
		"1/100 cup = 1 / 400 quart",
	)

	parseEq(t, "10 g", "0.01 kg", "10 g = 1 / 100 kg")

	parseEq(t, "9.8 kg m / s^2", "9.8 N", "9.8 kg m / s^2 = 9.8 N")

	parseEq(t, "9.8 m / s^2", "9.8 N / kg", "9.8 m / s^2 = 9.8 N / kg")

	unitEq(
		t,
		NewMul(NewFloat(9.8), NewUnit("m"), NewPow(NewUnit("s"), NewInt(-2))),
		NewMul(NewFloat(9.8), NewPow(NewUnit("s"), NewInt(-2)), NewUnit("m")),
		"9.8 m / s^2 = 9.8 s^-2 m",
	)

	unitEq(
		t,
		NewMul(NewInt(50), NewUnit("m"), NewPow(NewUnit("m"), NewInt(-1))),
		NewInt(50),
		"50 m / m = 50",
	)

	unitEq(
		t,
		NewUnit("tsp"),
		NewMul(
			NewRational(1, 3),
			NewRational(1, 16),
			NewRational(1, 16),
			NewFloat(3.785),
			NewUnit("L"),
		),
		"tsp reduces",
	)

	if compareEqual(t, NewMul(NewInt(50), NewUnit("m")), NewInt(50)) {
		t.Errorf("50 m != 50")
	}

	parseNeq(t, "50 m", "50 A", "50 m != 50 A")
	parseEq(t, "5000 mA", "5 A", "5000 mA = 5 A")
	parseNeq(t, "5 mA", "5 A", "5 mA != 5 A")

	parseNeq(t, "9.8 kg m / s^2", "9.8 J", "9.8 kg m / s^2 != 9.8 J")
	parseEq(t, "9.8 kg m / s^2", "9.8 J/m", "9.8 kg m / s^2 = 9.8 J/m")

	notEqualForms := [][2]string{
		{"mA", "A"},
		{"g", "kg"},
		{"kg m / s^2", "N"},
		{"m / s^2", "N / kg"},
	}
	for _, pair := range notEqualForms {
		if formEq(t, pair[0], pair[1]) {
			t.Errorf("%s !== %s", pair[0], pair[1])
		}
	}

	equalForms := [][2]string{
		{"A", "A"},
		{"kg", "kg"},
		{"kg m / s^2", "m kg / s^2"},
		{"m / s^2", "m / s^2"},
	}
	for _, pair := range equalForms {
		if !formEq(t, pair[0], pair[1]) {
			t.Errorf("%s === %s", pair[0], pair[1])
		}
	}

	if _, err := UnitParse("5 mBTU"); err == nil || err.(*Error).Message != "BTU does not allow prefixes" {
		t.Errorf("mBTU throws, got %v", err)
	}

	solveUnitVariable(t, "2.5 gal", "cup", NewInt(40))
	solveUnitVariable(t, "1 tsp", "cm^3", NewRational(3785, 768))
	solveUnitVariable(t, "1 dozen qt", "gal", NewInt(3))
	solveUnitVariable(t, "1 day", "sec", NewInt(60*60*24))
	solveUnitVariable(t, "5 kg m / s^2", "N", NewInt(5))
	solveUnitVariable(t, "5 x 10^5 N", "lb", NewInt(112404))

	parseMagnitude(t, "5 x 10^5 N", 500000)
	parseMagnitude(t, "1.23456 x 10^5 N", 123456)
	parseMagnitude(t, "3.14 x 10^-2 N", 0.0314)
}
