package cas

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

type goldenSpec struct {
	Input     string   `json:"i"`
	Functions []string `json:"f"`
	Separator string   `json:"d"`
}

type goldenRecord struct {
	Dialect   string             `json:"dialect"`
	Arch      string             `json:"arch"`
	Kind      string             `json:"k"`
	Input     string             `json:"i"`
	Functions []string           `json:"f"`
	Separator string             `json:"d"`
	Seed      int64              `json:"r"`
	Parsed    bool               `json:"p"`
	Err       string             `json:"err"`
	IsEq      bool               `json:"eq"`
	A         goldenSpec         `json:"a"`
	B         goldenSpec         `json:"b"`
	Ops       map[string]*string `json:"ops"`
}

func (s goldenSpec) options() *ParseOptions {
	if len(s.Functions) == 0 && s.Separator == "" {
		return nil
	}
	return &ParseOptions{Functions: s.Functions, DecimalSeparator: s.Separator}
}

func mulberry32(state uint32) func() float64 {
	return func() float64 {
		state += 0x6D2B79F5
		t := (state ^ (state >> 15)) * (1 | state)
		t = (t + (t^(t>>7))*(61|t)) ^ t
		return float64(t^(t>>14)) / 4294967296
	}
}

func goldenHash(name string) uint32 {
	hash := uint32(0x811c9dc5)
	for i := 0; i < len(name); i++ {
		hash ^= uint32(name[i])
		hash *= 0x01000193
	}
	return hash
}

func encNumber(value float64) string {
	if math.IsNaN(value) {
		return "n:nan"
	}
	return fmt.Sprintf("n:%016x", math.Float64bits(value))
}

func encString(value string) string {
	return "s:" + value
}

func encBool(value bool) string {
	if value {
		return "b:true"
	}
	return "b:false"
}

func encList(items ...string) string {
	return "a:[" + strings.Join(items, ",") + "]"
}

func encStrings(values []string) string {
	items := make([]string, len(values))
	for i, value := range values {
		items[i] = encString(value)
	}
	return encList(items...)
}

func encJSValue(value jsValue) string {
	switch value.kind {
	case jsNumberKind:
		return encNumber(value.num)
	case jsStringKind:
		return encString(value.str)
	case jsUndefinedKind:
		return "u"
	}
	return "o:object"
}

func encOutput(e Expr, text string) string {
	if lacksOutput(e) {
		return "u"
	}
	return encString(text)
}

func encTriple(e Expr) string {
	return encList(encString(e.Repr()), encString(e.Print()), encOutput(e, e.Tex()))
}

func encUnits(e Expr) string {
	units := e.GetUnits()
	items := make([]string, len(units))
	for i, unit := range units {
		items[i] = encList(encString(unit.Unit), encNumber(unit.Pow))
	}
	return encList(items...)
}

func encComparison(result CompareResult, err error) string {
	if err != nil {
		panic(err)
	}
	return encList(encBool(result.Equal), encString(result.Message), encBool(result.WrongVariableCase), encBool(result.WrongVariableNames))
}

var goldenValues = []float64{1.5, -2.25, 0, 3, 0.7, 10, -1, 2}

var goldenDefinitions = map[string]string{"f": "x^2+1", "g": "2x-3", "h": "x/2"}

var goldenFunctions = map[string]func(float64) float64{
	"f": func(x float64) float64 { return float64(x*x) + 1 },
	"g": func(x float64) float64 { return float64(2*x) - 3 },
	"h": func(x float64) float64 { return x / 2 },
}

func goldenVars(e Expr, shift int, opts *ParseOptions, compiled bool) Vars {
	vars := Vars{}
	for index, name := range e.GetVars(false) {
		vars[name] = goldenValues[(index+shift)%len(goldenValues)]
	}
	if opts != nil {
		for _, name := range opts.Functions {
			if compiled {
				if function, ok := goldenFunctions[name]; ok {
					vars[name] = function
				} else {
					vars[name] = func(x float64) float64 { return x }
				}
			} else if definition, ok := goldenDefinitions[name]; ok {
				vars[name] = definition
			} else {
				vars[name] = "x"
			}
		}
	}
	return vars
}

func goldenEval(e Expr, shift int, opts *ParseOptions) string {
	return encJSValue(e.evalJS(toJSVars(goldenVars(e, shift, opts, false)), opts))
}

func goldenCompile(e Expr, shift int, opts *ParseOptions) string {
	e.Codegen()
	return encJSValue(e.compileJS()(goldenVars(e, shift, opts, true)))
}

var goldenOps = map[string]func(e Expr, opts *ParseOptions) string{
	"print":       func(e Expr, _ *ParseOptions) string { return encString(e.Print()) },
	"repr":        func(e Expr, _ *ParseOptions) string { return encString(e.Repr()) },
	"tex":         func(e Expr, _ *ParseOptions) string { return encOutput(e, e.Tex()) },
	"asTex":       func(e Expr, _ *ParseOptions) string { return encString(e.AsTex(nil)) },
	"asTex_plain": func(e Expr, _ *ParseOptions) string { return encOutput(e, e.AsTex(&TexOptions{})) },
	"asTex_times": func(e Expr, _ *ParseOptions) string {
		return encString(e.AsTex(&TexOptions{Dynamic: true, Times: true}))
	},
	"asTex_display": func(e Expr, _ *ParseOptions) string {
		return encString(e.AsTex(&TexOptions{Display: true, Times: true}))
	},
	"normalize":       func(e Expr, _ *ParseOptions) string { return encTriple(e.Normalize()) },
	"strip":           func(e Expr, _ *ParseOptions) string { return encTriple(e.Strip()) },
	"strip_normalize": func(e Expr, _ *ParseOptions) string { return encString(e.Strip().Normalize().Print()) },
	"expand":          func(e Expr, _ *ParseOptions) string { return encTriple(e.Expand()) },
	"factor":          func(e Expr, _ *ParseOptions) string { return encTriple(e.Factor(nil)) },
	"factor_keepNegative": func(e Expr, _ *ParseOptions) string {
		return encTriple(e.Factor(&Options{KeepNegative: true}))
	},
	"collect": func(e Expr, _ *ParseOptions) string { return encTriple(e.Collect(nil)) },
	"collect_precise": func(e Expr, _ *ParseOptions) string {
		return encTriple(e.Collect(&Options{PreciseFloats: true}))
	},
	"expand_collect": func(e Expr, _ *ParseOptions) string { return encTriple(e.Expand().Collect(nil)) },
	"factor_collect": func(e Expr, _ *ParseOptions) string { return encTriple(e.Factor(nil).Collect(nil)) },
	"simplify":       func(e Expr, _ *ParseOptions) string { return encTriple(e.Simplify(nil)) },
	"simplify_once": func(e Expr, _ *ParseOptions) string {
		return encTriple(e.Simplify(&Options{Once: true}))
	},
	"simplify_precise": func(e Expr, _ *ParseOptions) string {
		return encTriple(e.Simplify(&Options{PreciseFloats: true}))
	},
	"isSimplified":        func(e Expr, _ *ParseOptions) string { return encBool(e.IsSimplified()) },
	"getVars":             func(e Expr, _ *ParseOptions) string { return encStrings(e.GetVars(false)) },
	"getVars_excludeFunc": func(e Expr, _ *ParseOptions) string { return encStrings(e.GetVars(true)) },
	"getConsts":           func(e Expr, _ *ParseOptions) string { return encStrings(e.GetConsts()) },
	"getUnits":            func(e Expr, _ *ParseOptions) string { return encUnits(e) },
	"getDenominator":      func(e Expr, _ *ParseOptions) string { return encTriple(e.GetDenominator()) },
	"isPositive":          func(e Expr, _ *ParseOptions) string { return encBool(e.IsPositive()) },
	"isNegative":          func(e Expr, _ *ParseOptions) string { return encBool(e.IsNegative()) },
	"isSubtract":          func(e Expr, _ *ParseOptions) string { return encBool(e.isSubtract()) },
	"isDivide":            func(e Expr, _ *ParseOptions) string { return encBool(e.isDivide()) },
	"isRoot":              func(e Expr, _ *ParseOptions) string { return encBool(e.isRoot()) },
	"needsExplicitMul":    func(e Expr, _ *ParseOptions) string { return encBool(e.needsExplicitMul()) },
	"asPositiveFactor":    func(e Expr, _ *ParseOptions) string { return encTriple(e.AsPositiveFactor()) },
	"negate":              func(e Expr, _ *ParseOptions) string { return encTriple(e.Negate()) },
	"asMul":               func(e Expr, _ *ParseOptions) string { return encTriple(e.asMul()) },
	"abs":                 func(e Expr, _ *ParseOptions) string { return encTriple(e.abs()) },
	"eval_0":              func(e Expr, opts *ParseOptions) string { return goldenEval(e, 0, opts) },
	"eval_1":              func(e Expr, opts *ParseOptions) string { return goldenEval(e, 1, opts) },
	"eval_2":              func(e Expr, opts *ParseOptions) string { return goldenEval(e, 2, opts) },
	"eval_3":              func(e Expr, opts *ParseOptions) string { return goldenEval(e, 3, opts) },
	"eval_empty": func(e Expr, opts *ParseOptions) string {
		return encJSValue(e.evalJS(toJSVars(Vars{}), opts))
	},
	"eval_none": func(e Expr, _ *ParseOptions) string { return encJSValue(e.evalJS(toJSVars(nil), nil)) },
	"codegen":   func(e Expr, _ *ParseOptions) string { return encOutput(e, e.Codegen()) },
	"compile_0": func(e Expr, opts *ParseOptions) string { return goldenCompile(e, 0, opts) },
	"compile_1": func(e Expr, opts *ParseOptions) string { return goldenCompile(e, 1, opts) },
	"compile_3": func(e Expr, opts *ParseOptions) string { return goldenCompile(e, 3, opts) },
	"self_compare": func(e Expr, _ *ParseOptions) string {
		return encComparison(Compare(e, e, nil))
	},
	"self_compare_form": func(e Expr, _ *ParseOptions) string {
		return encComparison(Compare(e, e, &CompareOptions{Form: true}))
	},
	"self_compare_simplify": func(e Expr, _ *ParseOptions) string {
		return encComparison(Compare(e, e, &CompareOptions{Simplify: true}))
	},
	"compare_simplified": func(e Expr, _ *ParseOptions) string {
		return encComparison(Compare(e, e.Simplify(nil), &CompareOptions{Form: true, Simplify: true}))
	},
	"compare_expanded": func(e Expr, _ *ParseOptions) string {
		return encComparison(Compare(e, e.Expand(), &CompareOptions{Form: true}))
	},
	"compare_factored": func(e Expr, _ *ParseOptions) string {
		return encComparison(Compare(e.Factor(nil), e, nil))
	},
	"compare_negated": func(e Expr, _ *ParseOptions) string {
		return encComparison(Compare(e, e.Negate(), nil))
	},
	"findGCD_self": func(e Expr, _ *ParseOptions) string { return encTriple(e.FindGCD(e)) },
	"findGCD_two":  func(e Expr, _ *ParseOptions) string { return encTriple(e.FindGCD(NewInt(2))) },
	"findGCD_x":    func(e Expr, _ *ParseOptions) string { return encTriple(e.FindGCD(NewVar("x", nil))) },
}

var goldenEqOps = map[string]func(e *Eq) string{
	"isEquality":        func(e *Eq) string { return encBool(e.IsEquality()) },
	"asExpr":            func(e *Eq) string { return encTriple(e.AsExpr(false)) },
	"asExpr_unfactored": func(e *Eq) string { return encTriple(e.AsExpr(true)) },
	"solve_x": func(e *Eq) string {
		return encTriple(e.SolveLinearEquationForVariable(NewVar("x", nil)))
	},
	"solve_y": func(e *Eq) string {
		return encTriple(e.SolveLinearEquationForVariable(NewVar("y", nil)))
	},
}

var goldenPairOps = map[string]func(a, b Expr) string{
	"kas_compare": func(a, b Expr) string { return encComparison(Compare(a, b, nil)) },
	"kas_compare_form": func(a, b Expr) string {
		return encComparison(Compare(a, b, &CompareOptions{Form: true}))
	},
	"kas_compare_simplify": func(a, b Expr) string {
		return encComparison(Compare(a, b, &CompareOptions{Simplify: true}))
	},
	"kas_compare_both": func(a, b Expr) string {
		return encComparison(Compare(a, b, &CompareOptions{Form: true, Simplify: true}))
	},
	"compare":  func(a, b Expr) string { return encBool(a.Compare(b)) },
	"sameForm": func(a, b Expr) string { return encBool(a.SameForm(b)) },
	"equals":   func(a, b Expr) string { return encBool(a.Equals(b)) },
	"sameVars": func(a, b Expr) string {
		result := a.SameVars(b)
		return encList(encBool(result.Equal), encBool(result.EqualIgnoringCase))
	},
	"findGCD": func(a, b Expr) string { return encTriple(a.FindGCD(b)) },
	"add":     func(a, b Expr) string { return encTriple(NewAdd(a, b).Simplify(nil)) },
	"mul":     func(a, b Expr) string { return encTriple(NewMul(a, b).Simplify(nil)) },
	"pow":     func(a, b Expr) string { return encTriple(NewPow(a, b).Simplify(nil)) },
}

func goldenUnitExpr(r *UnitParseResult, encode func(Expr) string) string {
	if r.Expr == nil {
		return "u"
	}
	return encode(r.Expr)
}

var goldenUnitOps = map[string]func(r *UnitParseResult) string{
	"unit":          func(r *UnitParseResult) string { return encTriple(r.Unit) },
	"unit_simplify": func(r *UnitParseResult) string { return encTriple(r.Unit.Simplify(nil)) },
	"unit_collect":  func(r *UnitParseResult) string { return encTriple(r.Unit.Collect(nil)) },
	"unit_getUnits": func(r *UnitParseResult) string { return encUnits(r.Unit) },
	"type":          func(r *UnitParseResult) string { return encString(r.Type) },
	"coefficient": func(r *UnitParseResult) string {
		return goldenUnitExpr(r, func(Expr) string { return encString(r.Coefficient) })
	},
	"expr": func(r *UnitParseResult) string { return goldenUnitExpr(r, encTriple) },
	"expr_simplify": func(r *UnitParseResult) string {
		return goldenUnitExpr(r, func(e Expr) string { return encTriple(e.Simplify(nil)) })
	},
	"expr_collect": func(r *UnitParseResult) string {
		return goldenUnitExpr(r, func(e Expr) string { return encTriple(e.Collect(nil)) })
	},
	"expr_getUnits": func(r *UnitParseResult) string { return goldenUnitExpr(r, encUnits) },
	"expr_eval": func(r *UnitParseResult) string {
		return goldenUnitExpr(r, func(e Expr) string { return encJSValue(e.evalJS(toJSVars(Vars{}), nil)) })
	},
}

func goldenRun(seed int64, name string, action func() string) (result string) {
	SetRandomSource(mulberry32(uint32(int32(seed)) ^ goldenHash(name)))
	defer func() {
		if recovered := recover(); recovered != nil {
			err := recoveredError(recovered).(*Error)
			if err.Name == "Error" {
				result = "E:Error:" + err.Message
			} else if err.Name == "InternalError" {
				result = "E:InternalError:" + err.Message
			} else {
				result = "E:" + err.Name
			}
		}
	}()
	return action()
}

func goldenNumbersClose(got, want string) bool {
	if !strings.HasPrefix(got, "n:") || !strings.HasPrefix(want, "n:") || got == "n:nan" || want == "n:nan" {
		return false
	}
	var a, b uint64
	if _, err := fmt.Sscanf(got[2:], "%x", &a); err != nil {
		return false
	}
	if _, err := fmt.Sscanf(want[2:], "%x", &b); err != nil {
		return false
	}
	x, y := math.Float64frombits(a), math.Float64frombits(b)
	if math.IsInf(x, 0) || math.IsInf(y, 0) {
		return false
	}
	return math.Abs(x-y) <= 1e-12*math.Max(math.Abs(x), math.Abs(y))
}

type goldenTally struct {
	total      int
	inexact    int
	mismatches map[string]int
	examples   map[string][]string
}

func (g *goldenTally) check(t *testing.T, label, name string, want *string, got string) {
	g.total++
	if want == nil {
		t.Errorf("%s: %s has no reference value", label, name)
		return
	}
	if got == *want {
		return
	}
	if goldenNumbersClose(got, *want) {
		g.inexact++
		if os.Getenv("CAS_GOLDEN_SHOW_INEXACT") != "" {
			t.Logf("inexact %s %s: got %s want %s", label, name, got, *want)
		}
		return
	}
	g.mismatches[name]++
	if len(g.examples[name]) < 4 {
		g.examples[name] = append(g.examples[name], fmt.Sprintf("%s\n      got  %s\n      want %s", label, got, *want))
	}
}

func openGolden(t *testing.T, path string) io.ReadCloser {
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("golden file %s not available: %v", path, err)
	}
	if !strings.HasSuffix(path, ".gz") {
		return file
	}
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatalf("golden file %s is not gzip: %v", path, err)
	}
	return reader
}

func goldenSpecLabel(spec goldenSpec) string {
	label := fmt.Sprintf("%q", spec.Input)
	if len(spec.Functions) > 0 {
		label += fmt.Sprintf(" functions=%v", spec.Functions)
	}
	if spec.Separator != "" {
		label += fmt.Sprintf(" separator=%q", spec.Separator)
	}
	return label
}

func runGoldenRecord(t *testing.T, tally *goldenTally, record *goldenRecord) {
	switch record.Kind {
	case "e":
		spec := goldenSpec{Input: record.Input, Functions: record.Functions, Separator: record.Separator}
		label := goldenSpecLabel(spec)
		opts := spec.options()
		expr, err := Parse(spec.Input, opts)
		parseWant := "parsed"
		if !record.Parsed {
			parseWant = "error:" + record.Err
		}
		parseGot := "parsed"
		if err != nil {
			parseGot = "error:" + err.(*Error).Message
		}
		tally.check(t, label, "parse", &parseWant, parseGot)
		if err != nil || !record.Parsed {
			return
		}
		_, isEq := expr.(*Eq)
		wantEq, gotEq := encBool(record.IsEq), encBool(isEq)
		tally.check(t, label, "isEq", &wantEq, gotEq)
		for name, want := range record.Ops {
			if op, ok := goldenOps[name]; ok {
				got := goldenRun(record.Seed, name, func() string {
					fresh, _ := Parse(spec.Input, opts)
					return op(fresh, opts)
				})
				tally.check(t, label, name, want, got)
				continue
			}
			eqOp, ok := goldenEqOps[name]
			if !ok {
				t.Fatalf("unknown golden op %q", name)
			}
			if !isEq {
				continue
			}
			got := goldenRun(record.Seed, name, func() string {
				fresh, _ := Parse(spec.Input, opts)
				return eqOp(fresh.(*Eq))
			})
			tally.check(t, label, name, want, got)
		}
	case "p":
		label := goldenSpecLabel(record.A) + " vs " + goldenSpecLabel(record.B)
		for name, want := range record.Ops {
			op, ok := goldenPairOps[name]
			if !ok {
				t.Fatalf("unknown golden pair op %q", name)
			}
			got := goldenRun(record.Seed, name, func() string {
				a, errA := Parse(record.A.Input, record.A.options())
				b, errB := Parse(record.B.Input, record.B.options())
				if errA != nil || errB != nil {
					return "parse failed"
				}
				return op(a, b)
			})
			tally.check(t, label, "pair:"+name, want, got)
		}
	case "u":
		label := fmt.Sprintf("unit %q", record.Input)
		result, err := UnitParse(record.Input)
		parseWant := "parsed"
		if !record.Parsed {
			parseWant = "error:" + record.Err
		}
		parseGot := "parsed"
		if err != nil {
			parseGot = "error:" + err.(*Error).Message
		}
		tally.check(t, label, "unitParse", &parseWant, parseGot)
		if err != nil || !record.Parsed {
			return
		}
		_ = result
		for name, want := range record.Ops {
			op, ok := goldenUnitOps[name]
			if !ok {
				t.Fatalf("unknown golden unit op %q", name)
			}
			got := goldenRun(record.Seed, name, func() string {
				fresh, freshErr := UnitParse(record.Input)
				if freshErr != nil {
					return "parse failed"
				}
				return op(fresh)
			})
			tally.check(t, label, "unit:"+name, want, got)
		}
	default:
		t.Fatalf("unknown golden record kind %q", record.Kind)
	}
}

func goldenRecordTimeout() time.Duration {
	if configured, err := time.ParseDuration(os.Getenv("CAS_GOLDEN_RECORD_TIMEOUT")); err == nil && configured > 0 {
		return configured
	}
	return 60 * time.Second
}

func checkGolden(t *testing.T, path string) {
	reader := openGolden(t, path)
	defer reader.Close()
	defer SetRandomSource(nil)

	tally := &goldenTally{mismatches: map[string]int{}, examples: map[string][]string{}}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 1<<20), 1<<28)
	records := 0
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		record := &goldenRecord{}
		if err := json.Unmarshal(line, record); err != nil {
			t.Fatalf("bad golden record: %v", err)
		}
		if record.Kind == "h" {
			if record.Dialect == "custom" {
				SetDefaultDialect(DialectPerseusCustom)
				defer SetDefaultDialect(DialectKAS)
			}
			if record.Arch == "x64" || record.Arch == "ia32" {
				withFusedMath(t, false)
			}
			continue
		}
		records++
		done := make(chan struct{})
		started := time.Now()
		go func() {
			defer close(done)
			runGoldenRecord(t, tally, record)
		}()
		select {
		case <-done:
		case <-time.After(goldenRecordTimeout()):
			t.Fatalf("golden record timed out: %s", string(line[:minInt(len(line), 300)]))
		}
		if elapsed := time.Since(started); elapsed > time.Second && os.Getenv("CAS_GOLDEN_SHOW_SLOW") != "" {
			t.Logf("slow record (%v): %s", elapsed, string(line[:minInt(len(line), 160)]))
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("reading golden file: %v", err)
	}
	if records == 0 {
		t.Fatalf("golden file %s is empty", path)
	}

	names := make([]string, 0, len(tally.mismatches))
	failed := 0
	for name, count := range tally.mismatches {
		names = append(names, name)
		failed += count
	}
	sort.Strings(names)
	for _, name := range names {
		t.Errorf("%s: %d mismatches\n    %s", name, tally.mismatches[name], strings.Join(tally.examples[name], "\n    "))
	}
	t.Logf("%d records, %d comparisons, %d mismatches, %d numeric results within 1e-12 of the reference", records, tally.total, failed, tally.inexact)
	if tally.inexact > 0 && os.Getenv("CAS_GOLDEN_TOLERATE") == "" {
		t.Errorf("%d numeric results are not bit-identical to the reference", tally.inexact)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestGoldenMatchesReference(t *testing.T) {
	path := os.Getenv("CAS_GOLDEN")
	if path == "" {
		path = "testdata/golden.jsonl.gz"
	}
	withFusedMath(t, true)
	checkGolden(t, path)
}

func TestGoldenMatchesCustomReference(t *testing.T) {
	path := os.Getenv("CAS_GOLDEN_CUSTOM")
	if path == "" {
		path = "testdata/golden_custom.jsonl.gz"
	}
	withFusedMath(t, true)
	checkGolden(t, path)
}

func TestGoldenMatchesX64Reference(t *testing.T) {
	checkGolden(t, "testdata/golden_x64.jsonl.gz")
}

func TestGoldenMatchesCustomX64Reference(t *testing.T) {
	checkGolden(t, "testdata/golden_custom_x64.jsonl.gz")
}
