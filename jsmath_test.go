package cas

import (
	"bufio"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

func parseBits(t *testing.T, text string) float64 {
	t.Helper()
	bits, err := strconv.ParseUint(text, 16, 64)
	if err != nil {
		t.Fatalf("bad bits %q: %v", text, err)
	}
	return math.Float64frombits(bits)
}

func sameFloat(a, b float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return math.Float64bits(a) == math.Float64bits(b)
}

func ulpDistance(a, b float64) uint64 {
	x, y := math.Float64bits(a), math.Float64bits(b)
	if x > y {
		return x - y
	}
	return y - x
}

func withFusedMath(t *testing.T, fused bool) {
	t.Helper()
	previous := fusedMath.Load()
	fusedMath.Store(fused)
	t.Cleanup(func() { fusedMath.Store(previous) })
}

func checkMathGolden(t *testing.T, path string, unaryTolerance, powTolerance uint64) {
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("golden file %s not available: %v", path, err)
	}
	defer file.Close()

	unary := map[string]func(float64) float64{
		"exp":  jsExp,
		"log":  jsLog,
		"sin":  jsSin,
		"cos":  jsCos,
		"tan":  jsTan,
		"atan": jsAtan,
		"asin": jsAsin,
		"acos": jsAcos,
	}
	totals := map[string]int{}
	inexact := map[string]int{}
	mismatches := map[string]int{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 {
			continue
		}
		name := fields[0]
		totals[name]++
		var got, want float64
		var input string
		tolerance := unaryTolerance
		if name == "pow" {
			x, y := parseBits(t, fields[1]), parseBits(t, fields[2])
			want = parseBits(t, fields[3])
			got = jsPow(x, y)
			input = strconv.FormatFloat(x, 'g', -1, 64) + ", " + strconv.FormatFloat(y, 'g', -1, 64)
			tolerance = powTolerance
		} else {
			x := parseBits(t, fields[1])
			want = parseBits(t, fields[2])
			got = unary[name](x)
			input = strconv.FormatFloat(x, 'g', -1, 64)
		}
		if sameFloat(got, want) {
			continue
		}
		inexact[name]++
		if math.IsNaN(got) || math.IsNaN(want) || ulpDistance(got, want) > tolerance {
			mismatches[name]++
			if mismatches[name] <= 6 {
				t.Errorf("%s(%s) = %v (%x), want %v (%x)", name, input, got, math.Float64bits(got), want, math.Float64bits(want))
			}
		}
	}
	for name, count := range mismatches {
		t.Errorf("%s: %d mismatches out of %d", name, count, totals[name])
	}
	for name, count := range inexact {
		t.Logf("%s: %d of %d differ from the reference within tolerance", name, count, totals[name])
	}
	if len(totals) == 0 {
		t.Fatalf("golden file %s is empty", path)
	}
}

func TestMathMatchesReference(t *testing.T) {
	withFusedMath(t, true)
	checkMathGolden(t, "testdata/math_golden.txt", 0, 1)
}

func TestMathUnfusedMatchesX64Reference(t *testing.T) {
	withFusedMath(t, false)
	checkMathGolden(t, "testdata/math_golden_x64.txt", 0, 1)
}

func TestPowIsCorrectlyRounded(t *testing.T) {
	path := os.Getenv("CAS_POW_GOLDEN")
	if path == "" {
		path = "testdata/pow_golden.txt"
	}
	checkMathGolden(t, path, 0, 0)
}

func TestMathMatchesReferenceLarge(t *testing.T) {
	path := os.Getenv("CAS_MATH_GOLDEN")
	if path == "" {
		t.Skip("CAS_MATH_GOLDEN not set")
	}
	withFusedMath(t, true)
	checkMathGolden(t, path, 0, 1)
}
