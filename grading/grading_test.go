package grading

import (
	"bufio"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/quizizz/cas"
)

type gradingCase struct {
	Kind        string          `json:"kind"`
	Seed        uint32          `json:"seed"`
	Args        json.RawMessage `json:"args"`
	Unsupported bool            `json:"unsupported"`
	Correct     bool            `json:"correct"`
	Thrown      *string         `json:"thrown"`
	Errors      []string        `json:"errors"`
}

func mulberry32(state uint32) func() float64 {
	return func() float64 {
		state += 0x6D2B79F5
		t := (state ^ state>>15) * (1 | state)
		t = (t + (t^t>>7)*(61|t)) ^ t
		return float64(t^t>>14) / 4294967296
	}
}

func restoreSentinels(value interface{}) interface{} {
	switch typed := value.(type) {
	case []interface{}:
		for i, item := range typed {
			typed[i] = restoreSentinels(item)
		}
	case *Object:
		if len(typed.keys) == 1 && typed.keys[0] == "$u" {
			return Undefined
		}
		for _, key := range typed.keys {
			typed.values[key] = restoreSentinels(typed.values[key])
		}
	}
	return value
}

func loadCases(t testing.TB) []gradingCase {
	t.Helper()
	file, err := os.Open("testdata/cases.jsonl")
	if err != nil {
		t.Fatalf("cases not available: %v", err)
	}
	defer file.Close()
	var cases []gradingCase
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<26)
	for scanner.Scan() {
		if len(scanner.Bytes()) == 0 {
			continue
		}
		var item gradingCase
		if err := json.Unmarshal(scanner.Bytes(), &item); err != nil {
			t.Fatalf("bad case: %v", err)
		}
		cases = append(cases, item)
	}
	return cases
}

func caseArgs(t testing.TB, item gradingCase) []interface{} {
	t.Helper()
	decoded, err := FromJSON(item.Args)
	if err != nil {
		t.Fatalf("bad case arguments: %v", err)
	}
	args, ok := restoreSentinels(decoded).([]interface{})
	if !ok || len(args) != 3 {
		t.Fatalf("case arguments are not a list of three")
	}
	return args
}

func runCase(evaluator Evaluator, kind string, args []interface{}) (Result, error) {
	if kind == "equation" {
		return evaluator.EvaluateEquation(args[0], args[1], args[2])
	}
	return evaluator.EvaluateGraphing(args[0], args[1], args[2])
}

func TestMatchesGameServiceReference(t *testing.T) {
	cas.SetFloatModel(cas.FloatModelFused)
	defer cas.SetFloatModel(cas.FloatModelNative)
	defer cas.SetRandomSource(nil)

	cases := loadCases(t)
	if len(cases) < 600 {
		t.Fatalf("only %d cases loaded", len(cases))
	}
	unsupported := 0
	for index, item := range cases {
		args := caseArgs(t, item)
		cas.SetRandomSource(mulberry32(item.Seed))
		result, err := runCase(Evaluator{}, item.Kind, args)
		label := item.Kind + " case " + string(item.Args)
		if failure, ok := err.(*Error); ok && failure.Kind == Unsupported {
			unsupported++
			if !item.Unsupported {
				t.Errorf("%d %s: unexpectedly unsupported: %s", index, label, failure.Message)
			}
			continue
		}
		if item.Unsupported {
			t.Errorf("%d %s: expected to be reported as unsupported", index, label)
			continue
		}
		if item.Thrown != nil {
			failure, ok := err.(*Error)
			if !ok || failure.Kind != Thrown || failure.Message != *item.Thrown {
				t.Errorf("%d %s: want thrown %q, got result %+v error %v", index, label, *item.Thrown, result, err)
			}
		} else if err != nil {
			t.Errorf("%d %s: unexpected error %v", index, label, err)
			continue
		} else if result.Correct != item.Correct {
			t.Errorf("%d %s: want correct=%v, got %v", index, label, item.Correct, result.Correct)
		}
		want := item.Errors
		got := result.Errors
		if len(want) == 0 && len(got) == 0 {
			continue
		}
		if !reflect.DeepEqual(want, got) {
			t.Errorf("%d %s: want trace %q, got %q", index, label, want, got)
		}
	}
	t.Logf("%d cases, %d reported as unsupported", len(cases), unsupported)
}

type equationMath struct {
	Latex []string          `json:"latex"`
	Meta  map[string]string `json:"meta,omitempty"`
}

type equationAnswer struct {
	Math *equationMath `json:"math,omitempty"`
}

type equationResponse struct {
	Value string            `json:"value"`
	Meta  map[string]string `json:"meta,omitempty"`
}

func TestInputFormsAgree(t *testing.T) {
	degree := map[string]string{"angleMode": "degree"}
	forms := [][2]interface{}{
		{
			equationResponse{Value: "\\sin(30)+x", Meta: degree},
			equationAnswer{Math: &equationMath{Latex: []string{"x+0.5"}, Meta: degree}},
		},
		{
			&equationResponse{Value: "\\sin(30)+x", Meta: degree},
			&equationAnswer{Math: &equationMath{Latex: []string{"x+0.5"}, Meta: degree}},
		},
		{
			map[string]interface{}{"value": "\\sin(30)+x", "meta": map[string]interface{}{"angleMode": "degree"}},
			map[string]interface{}{"math": map[string]interface{}{"latex": []interface{}{"x+0.5"}, "meta": map[string]interface{}{"angleMode": "degree"}}},
		},
		{
			json.RawMessage(`{"value":"\\sin(30)+x","meta":{"angleMode":"degree"}}`),
			json.RawMessage(`{"math":{"latex":["x+0.5"],"meta":{"angleMode":"degree"}}}`),
		},
		{
			[]byte(`{"value":"\\sin(30)+x","meta":{"angleMode":"degree"}}`),
			[]byte(`{"math":{"latex":["x+0.5"],"meta":{"angleMode":"degree"}}}`),
		},
		{
			NewObject().Set("value", "\\sin(30)+x").Set("meta", NewObject().Set("angleMode", "degree")),
			NewObject().Set("math", NewObject().Set("latex", []interface{}{"x+0.5"}).Set("meta", NewObject().Set("angleMode", "degree"))),
		},
	}
	for index, form := range forms {
		result, err := EvaluateEquation(form[0], form[1], "equivalence")
		if err != nil || !result.Correct || len(result.Errors) != 0 {
			t.Errorf("form %d: got %+v, %v", index, result, err)
		}
		result, err = EvaluateEquation(form[0], form[1], Undefined)
		if err != nil || !result.Correct {
			t.Errorf("form %d with default matcher: got %+v, %v", index, result, err)
		}
		result, err = EvaluateEquation(form[0], form[1], "exact")
		if err != nil || result.Correct {
			t.Errorf("form %d with exact matcher: got %+v, %v", index, result, err)
		}
	}
}

func TestGraphingFromJSON(t *testing.T) {
	response := json.RawMessage(`[{"type":"GraphicalObject","value":[{"plots":[{"type":"Linear","equation":"y<2x+1"}],"inequalityRegionPoints":[{"loc":{"x":3,"y":1}}]}]}]`)
	structure := json.RawMessage(`{"graphs":[{"plotId":"a","type":"Linear","equation":"y<1+2x"},{"plotId":"b","type":"Linear","equation":"y=5"}],"settings":{"graphData":{"hasInequality":true}}}`)
	result, err := EvaluateGraphing(response, []string{"a"}, structure)
	if err != nil || !result.Correct {
		t.Errorf("matching graph: got %+v, %v", result, err)
	}
	result, err = EvaluateGraphing(response, []string{"a", "b"}, structure)
	if err != nil || result.Correct {
		t.Errorf("graph with a missing plot: got %+v, %v", result, err)
	}
	outside := json.RawMessage(`[{"type":"GraphicalObject","value":[{"plots":[{"type":"Linear","equation":"y<2x+1"}],"inequalityRegionPoints":[{"loc":{"x":0,"y":9}}]}]}]`)
	result, err = EvaluateGraphing(outside, []string{"a"}, structure)
	if err != nil || result.Correct {
		t.Errorf("region point outside: got %+v, %v", result, err)
	}
}

func TestTimeLimitStopsRunawayAnswer(t *testing.T) {
	nested := strings.Repeat("|x+", 40) + "x" + strings.Repeat("|", 40)
	response := map[string]interface{}{"value": nested}
	key := map[string]interface{}{"math": map[string]interface{}{"latex": []interface{}{"x"}}}
	started := time.Now()
	_, err := Evaluator{TimeLimit: 50 * time.Millisecond}.EvaluateEquation(response, key, "equivalence")
	expectKind(t, "nested absolute values", err, LimitExceeded)
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Errorf("took %v to stop", elapsed)
	}
	result, err := Evaluator{TimeLimit: 50 * time.Millisecond}.EvaluateEquation(map[string]interface{}{"value": "x"}, key, "equivalence")
	if err != nil || !result.Correct {
		t.Errorf("evaluation after a stopped one: got %+v, %v", result, err)
	}
}

func TestTimeLimitStopsLargeExpansion(t *testing.T) {
	response := map[string]interface{}{"value": "y=\\left(x-3\\right)^218"}
	key := map[string]interface{}{"math": map[string]interface{}{"latex": []interface{}{"y=\\left(x-3\\right)^2+18"}}}
	started := time.Now()
	_, err := Evaluator{TimeLimit: 200 * time.Millisecond}.EvaluateEquation(response, key, "equivalence")
	expectKind(t, "mistyped exponent", err, LimitExceeded)
	if elapsed := time.Since(started); elapsed > 600*time.Millisecond {
		t.Errorf("took %v to stop", elapsed)
	}
}

func TestTimeLimitIsHonouredAcrossPhases(t *testing.T) {
	size := DefaultMaxInputLength
	shapes := map[string]string{
		"expansion":   "y=(x+y+1)^{40}",
		"multinomial": "(a+b+c+d)^{12}=x",
		"product":     strings.Repeat("(x+1)", size/5-1),
		"variables":   strings.Repeat("abcdefghijklmnopqrstuvwxyz", size/26-1),
		"fractions":   "y=" + strings.Repeat("\\frac{x+1}{x-1}+", 200) + "1",
		"logarithms":  strings.Repeat("\\ln(", 600) + "x" + strings.Repeat(")", 600),
		"recursion":   "y=3^{-(x-4)-6}",
		"absolute":    strings.Repeat("|x+", 40) + "x" + strings.Repeat("|", 40),
	}
	for name, input := range shapes {
		for _, limit := range []time.Duration{10 * time.Millisecond, 40 * time.Millisecond, 150 * time.Millisecond} {
			started := time.Now()
			_, err := Evaluator{TimeLimit: limit}.EvaluateEquation(
				map[string]interface{}{"value": input},
				map[string]interface{}{"math": map[string]interface{}{"latex": []interface{}{input + "+1"}}},
				"equivalence")
			elapsed := time.Since(started)
			if err != nil {
				expectKind(t, name, err, LimitExceeded)
			}
			if elapsed > limit+500*time.Millisecond {
				t.Errorf("%s with a limit of %v returned after %v", name, limit, elapsed)
			}
		}
	}
}

func TestTimeLimitStopsOversizedGraph(t *testing.T) {
	var plots, graphs, answer []interface{}
	for index := 0; index < 3000; index++ {
		id := "p" + strings.Repeat("x", index%7) + string(rune('a'+index%26)) + strings.Repeat("y", index/26)
		plots = append(plots, map[string]interface{}{"type": "Linear", "equation": "y=x+1"})
		graphs = append(graphs, map[string]interface{}{"plotId": id, "type": "Linear", "equation": "y=x+2"})
		answer = append(answer, id)
	}
	started := time.Now()
	_, err := Evaluator{TimeLimit: 100 * time.Millisecond}.EvaluateGraphing(
		[]interface{}{map[string]interface{}{"type": "PlotObject", "value": plots}},
		answer,
		map[string]interface{}{"graphs": graphs, "settings": map[string]interface{}{}},
	)
	expectKind(t, "oversized graph", err, LimitExceeded)
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Errorf("took %v to stop", elapsed)
	}
}

func expectKind(t *testing.T, label string, err error, kind ErrorKind) {
	t.Helper()
	failure, ok := err.(*Error)
	if !ok || failure.Kind != kind {
		t.Errorf("%s: want %v error, got %v", label, kind, err)
	}
}

func TestInputLimit(t *testing.T) {
	long := strings.Repeat("x+", DefaultMaxInputLength/2) + "x"
	key := map[string]interface{}{"math": map[string]interface{}{"latex": []interface{}{"x"}}}
	_, err := EvaluateEquation(map[string]interface{}{"value": long}, key, "equivalence")
	expectKind(t, "long answer", err, LimitExceeded)
	_, err = EvaluateEquation(map[string]interface{}{"value": "x"}, map[string]interface{}{"math": map[string]interface{}{"latex": []interface{}{long}}}, "equivalence")
	expectKind(t, "long key", err, LimitExceeded)

	result, err := Evaluator{MaxInputLength: -1}.EvaluateEquation(map[string]interface{}{"value": long}, key, "equivalence")
	if err != nil || result.Correct {
		t.Errorf("unlimited evaluator: got %+v, %v", result, err)
	}
	result, err = Evaluator{MaxInputLength: 8}.EvaluateEquation(map[string]interface{}{"value": "x+1"}, key, "equivalence")
	if err != nil || result.Correct {
		t.Errorf("short input under a small limit: got %+v, %v", result, err)
	}
	_, err = Evaluator{MaxInputLength: 8}.EvaluateEquation(map[string]interface{}{"value": "x+1+1+1+1"}, key, "equivalence")
	expectKind(t, "small limit", err, LimitExceeded)

	exact, err := EvaluateEquation(map[string]interface{}{"value": long}, map[string]interface{}{"math": map[string]interface{}{"latex": []interface{}{long}}}, "exact")
	if err != nil || !exact.Correct {
		t.Errorf("exact matcher is not length limited: got %+v, %v", exact, err)
	}

	plot := map[string]interface{}{"type": "Linear", "equation": "y=" + long}
	_, err = EvaluateGraphing(
		[]interface{}{map[string]interface{}{"type": "PlotObject", "value": []interface{}{plot}}},
		[]interface{}{"a"},
		map[string]interface{}{"graphs": []interface{}{map[string]interface{}{"plotId": "a", "type": "Linear", "equation": "y=x"}}, "settings": map[string]interface{}{}},
	)
	expectKind(t, "long plot equation", err, LimitExceeded)
}

func TestWorstCaseWithinLimitsIsBounded(t *testing.T) {
	size := DefaultMaxInputLength
	shapes := map[string]string{
		"parens":    strings.Repeat("(", size/2-1) + "x" + strings.Repeat(")", size/2-1),
		"fractions": strings.Repeat("\\frac{1}{", size/10-1) + "x" + strings.Repeat("}", size/10-1),
		"roots":     strings.Repeat("\\sqrt{", size/7-1) + "x" + strings.Repeat("}", size/7-1),
		"powers":    strings.Repeat("x^", size/2-1) + "x",
		"sum":       strings.Repeat("x+", size/2-1) + "x",
		"product":   strings.Repeat("(x+1)", size/5-1),
		"variables": strings.Repeat("abcdefghijklmnopqrstuvwxyz", size/26-1),
		"equals":    strings.Repeat("x=", size/2-1) + "x",
		"minus":     strings.Repeat("-", size-1) + "x",
		"digits":    strings.Repeat("9", size-1),
		"abs":       strings.Repeat("|x+", size/6-1) + "x" + strings.Repeat("|", size/6-1),
		"trig":      strings.Repeat("\\sin ", size/5-1) + "x",
		"mixed":     strings.Repeat("1\\frac{1}{2}", size/12-1),
		"degrees":   strings.Repeat("\\sin(30)", size/8-1),
		"open":      strings.Repeat("\\frac{", size/6-1),
		"bigpower":  "(x+y+z+1)^{99999}=(x+y+z+1)^{99999}",
	}
	degree := map[string]interface{}{"angleMode": "degree"}
	for name, input := range shapes {
		if len(input) > size {
			t.Fatalf("%s: shape is longer than the limit", name)
		}
		started := time.Now()
		_, err := EvaluateEquation(
			map[string]interface{}{"value": input, "meta": degree},
			map[string]interface{}{"math": map[string]interface{}{"latex": []interface{}{input}, "meta": degree}},
			"equivalence",
		)
		elapsed := time.Since(started)
		outcome := "graded"
		if err != nil {
			failure, ok := err.(*Error)
			if !ok || failure.Kind != LimitExceeded {
				t.Errorf("%s: unexpected error %v", name, err)
			}
			outcome = "stopped by the time limit"
		}
		if elapsed > DefaultTimeLimit+time.Second {
			t.Errorf("%s: took %v", name, elapsed)
		}
		t.Logf("%-10s %-12v %s", name, elapsed.Round(time.Microsecond), outcome)
	}
}

func TestOddInputsNeverPanic(t *testing.T) {
	values := []interface{}{
		nil, Undefined, "", "x", 0, 1.5, true, int64(7), uint8(3), float32(2.5), json.Number("12"), json.Number("bad"),
		[]interface{}{}, []interface{}{nil}, []string{"a"}, map[string]interface{}{}, map[string]interface{}{"value": nil},
		map[string]interface{}{"value": []interface{}{map[string]interface{}{"plots": nil}}}, json.RawMessage(`{"value":`),
		json.RawMessage(`[{"type":"GraphicalObject","value":[{"plots":[{"type":"Points","data":{"points":"abc"}}]}]}]`),
		[]byte(`not json`), NewObject(), NewOpaque(), struct{ Value chan int }{}, func() {}, &equationResponse{Value: "x"},
		(*equationResponse)(nil), map[string]interface{}{"math": map[string]interface{}{"latex": "xyz"}},
		map[string]interface{}{"graphs": []interface{}{map[string]interface{}{"plotId": "a", "type": "Points", "data": map[string]interface{}{"points": "abc"}}}},
	}
	for _, first := range values {
		for _, second := range values {
			for _, third := range []interface{}{"equivalence", "exact", nil, Undefined, 3, []interface{}{"a"}} {
				if _, err := EvaluateEquation(first, second, third); err != nil {
					if failure, ok := err.(*Error); !ok || failure.Kind == Internal {
						t.Errorf("equation(%#v, %#v, %#v): %v", first, second, third, err)
					}
				}
				if _, err := EvaluateGraphing(first, third, second); err != nil {
					if failure, ok := err.(*Error); !ok || failure.Kind == Internal {
						t.Errorf("graphing(%#v, %#v, %#v): %v", first, third, second, err)
					}
				}
			}
		}
	}
}

func TestConcurrentEvaluation(t *testing.T) {
	cases := loadCases(t)
	type prepared struct {
		kind string
		args []interface{}
	}
	var items []prepared
	for _, item := range cases {
		if !item.Unsupported {
			items = append(items, prepared{kind: item.Kind, args: caseArgs(t, item)})
		}
	}
	const workers = 8
	var group sync.WaitGroup
	failures := make(chan string, workers)
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func(offset int) {
			defer group.Done()
			for step := range items {
				item := items[(step*7+offset*131)%len(items)]
				_, err := runCase(Evaluator{TimeLimit: time.Minute}, item.kind, item.args)
				if failure, ok := err.(*Error); ok && failure.Kind != Thrown {
					select {
					case failures <- failure.Error():
					default:
					}
					return
				}
			}
		}(worker)
	}
	group.Wait()
	close(failures)
	for failure := range failures {
		t.Errorf("concurrent evaluation failed: %s", failure)
	}
}

func FuzzEvaluateEquation(f *testing.F) {
	for _, item := range loadCases(f) {
		if item.Kind != "equation" || item.Unsupported {
			continue
		}
		args := caseArgs(f, item)
		answer, _ := lodashGet(args[0], []string{"value"}, "").(string)
		key, _ := lodashGet(args[1], []string{"math", "latex", "0"}, "").(string)
		f.Add(answer, key, true)
		f.Add(answer, key, false)
	}
	f.Fuzz(func(t *testing.T, answer, key string, degrees bool) {
		response := NewObject().Set("value", answer)
		math := NewObject().Set("latex", []interface{}{key})
		if degrees {
			response.Set("meta", NewObject().Set("angleMode", "degree"))
			math.Set("meta", NewObject().Set("angleMode", "degree"))
		}
		started := time.Now()
		_, err := EvaluateEquation(response, NewObject().Set("math", math), "equivalence")
		if failure, ok := err.(*Error); ok && failure.Kind != LimitExceeded {
			t.Fatalf("%q against %q: %v", answer, key, err)
		}
		if elapsed := time.Since(started); elapsed > 5*time.Second {
			t.Fatalf("%q against %q took %v", answer, key, elapsed)
		}
	})
}

func BenchmarkEvaluateEquation(b *testing.B) {
	benchmarks := map[string][2]string{
		"number":     {"12", "12"},
		"linear":     {"y=2x+1", "2x-y=-1"},
		"polynomial": {"x^2-1", "(x-1)(x+1)"},
		"fraction":   {"1\\frac{1}{2}x+\\frac{3}{4}", "\\frac{6x+3}{4}"},
		"radical":    {"x^{2}y^{2}\\sqrt[4]{y}", "x^2y^2y^{0.25}"},
		"wrong":      {"x+2", "x+1"},
		"unparsable": {"x+", "x+1"},
	}
	for name, pair := range benchmarks {
		response := NewObject().Set("value", pair[0])
		answer := NewObject().Set("math", NewObject().Set("latex", []interface{}{pair[1]}))
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := EvaluateEquation(response, answer, "equivalence"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkEvaluateGraphing(b *testing.B) {
	response := json.RawMessage(`[{"type":"GraphicalObject","value":[{"plots":[{"type":"Linear","equation":"y<2x+1"}],"inequalityRegionPoints":[{"loc":{"x":3,"y":1}}]}]}]`)
	structure := json.RawMessage(`{"graphs":[{"plotId":"a","type":"Linear","equation":"y<1+2x"}],"settings":{"graphData":{"hasInequality":true}}}`)
	answer := []interface{}{"a"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := EvaluateGraphing(response, answer, structure); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEvaluateEquationParallel(b *testing.B) {
	response := NewObject().Set("value", "y=2x+1")
	answer := NewObject().Set("math", NewObject().Set("latex", []interface{}{"2x-y=-1"}))
	b.ReportAllocs()
	b.RunParallel(func(worker *testing.PB) {
		for worker.Next() {
			if _, err := EvaluateEquation(response, answer, "equivalence"); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func FuzzEvaluateGraphing(f *testing.F) {
	for _, item := range loadCases(f) {
		if item.Kind != "graphing" {
			continue
		}
		var args []json.RawMessage
		if err := json.Unmarshal(item.Args, &args); err != nil || len(args) != 3 {
			f.Fatalf("bad case arguments: %v", err)
		}
		f.Add([]byte(args[0]), []byte(args[1]), []byte(args[2]))
	}
	f.Fuzz(func(t *testing.T, response, answer, structure []byte) {
		started := time.Now()
		_, err := EvaluateGraphing(json.RawMessage(response), json.RawMessage(answer), json.RawMessage(structure))
		if failure, ok := err.(*Error); ok && failure.Kind == Internal {
			t.Fatalf("%s / %s / %s: %v", response, answer, structure, err)
		}
		if elapsed := time.Since(started); elapsed > 5*time.Second {
			t.Fatalf("%s / %s / %s took %v", response, answer, structure, elapsed)
		}
	})
}
