package cas

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func expectRangeError(t *testing.T, label string, action func()) {
	t.Helper()
	err := Try(action)
	if err == nil {
		t.Errorf("%s: expected RangeError, got no error", label)
		return
	}
	if kasError := err.(*Error); kasError.Name != "RangeError" {
		t.Errorf("%s: expected RangeError, got %v", label, err)
	}
}

func TestRunawayRecursionRaisesRangeError(t *testing.T) {
	expectRangeError(t, "cyclic simplify", func() {
		NewPow(mustParse(t, "(z+2)/(x+y)", nil), mustParse(t, "(z+2)/4", nil)).Simplify(nil)
	})
	expectRangeError(t, "unbounded denominator", func() {
		expr := mustParse(t, "{e^{x+1}}^{-1}=1\\div 1000.1^-1", nil)
		if _, err := Compare(expr, expr.Expand(), &CompareOptions{Form: true}); err != nil {
			panic(err)
		}
	})
	functions := &ParseOptions{Functions: []string{"f", "g"}}
	expectRangeError(t, "self-referential function", func() {
		mustParse(t, "f(x)", functions).Eval(Vars{"f": "f(x)", "x": 1.0}, functions)
	})
	expectRangeError(t, "mutually recursive functions", func() {
		mustParse(t, "f(x)", functions).Eval(Vars{"f": "g(x)", "g": "f(x+1)", "x": 1.0}, functions)
	})
}

func TestDeepNestingWithinReferenceLimits(t *testing.T) {
	const depth = 1200
	shapes := map[string]string{
		"sqrt":     strings.Repeat("sqrt(", depth) + "x" + strings.Repeat(")", depth),
		"abs":      strings.Repeat("abs(", depth) + "x" + strings.Repeat(")", depth),
		"pow":      strings.Repeat("x^", depth) + "x",
		"powparen": strings.Repeat("(x^", depth) + "x" + strings.Repeat(")", depth),
		"addparen": strings.Repeat("(x+", depth) + "x" + strings.Repeat(")", depth),
		"sin":      strings.Repeat("sin ", depth) + "x",
		"minus":    strings.Repeat("-", depth) + "x",
		"frac":     strings.Repeat("\\frac{1}{", depth) + "x" + strings.Repeat("}", depth),
	}
	for name, input := range shapes {
		expr := mustParse(t, input, nil)
		operations := map[string]func(){
			"print":     func() { expr.Print() },
			"repr":      func() { expr.Repr() },
			"tex":       func() { expr.Tex() },
			"normalize": func() { expr.Normalize() },
			"expand":    func() { expr.Expand() },
			"factor":    func() { expr.Factor(nil) },
			"collect":   func() { expr.Collect(nil) },
			"simplify":  func() { expr.Simplify(nil) },
			"getVars":   func() { expr.GetVars(false) },
			"eval":      func() { expr.Eval(Vars{"x": 0.5}, nil) },
		}
		for operation, action := range operations {
			if err := Try(action); err != nil {
				t.Errorf("%s nested %d deep: %s failed: %v", name, depth, operation, err)
			}
		}
	}
}

func runawayInput() string {
	return strings.Repeat("|x+", 40) + "x" + strings.Repeat("|", 40)
}

func TestTimeLimitStopsRunawayWork(t *testing.T) {
	expr := mustParse(t, runawayInput(), nil)
	started := time.Now()
	err := Try(func() {
		WithTimeLimit(50*time.Millisecond, func() {
			expr.Collect(nil)
		})
	})
	if !IsLimitError(err) {
		t.Fatalf("expected a limit error, got %v", err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Errorf("took %v to stop", elapsed)
	}
	if _, err := Compare(mustParse(t, "x+1", nil), mustParse(t, "1+x", nil), nil); err != nil {
		t.Errorf("work after a stopped evaluation failed: %v", err)
	}
	if count := timeLimitCount.Load(); count != 0 {
		t.Errorf("%d time limits still registered", count)
	}
}

func TestTimeLimitAppliesOnlyToItsGoroutine(t *testing.T) {
	const workers = 6
	var group sync.WaitGroup
	results := make([]error, workers)
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			if index == 0 {
				expr, _ := Parse(runawayInput(), nil)
				results[index] = Try(func() {
					WithTimeLimit(100*time.Millisecond, func() { expr.Collect(nil) })
				})
				return
			}
			results[index] = Try(func() {
				WithTimeLimit(time.Minute, func() {
					deadline := time.Now().Add(400 * time.Millisecond)
					for time.Now().Before(deadline) {
						left, _ := Parse("(x+1)^2+\\frac{y}{3}", nil)
						right, _ := Parse("x^2+2x+1+\\frac{y}{3}", nil)
						if result, err := Compare(left, right, nil); err != nil || !result.Equal {
							panic(&Error{Name: "Error", Message: "comparison failed while another goroutine was limited"})
						}
					}
				})
			})
		}(worker)
	}
	group.Wait()
	if !IsLimitError(results[0]) {
		t.Errorf("limited goroutine: expected a limit error, got %v", results[0])
	}
	for index := 1; index < workers; index++ {
		if results[index] != nil {
			t.Errorf("goroutine %d: %v", index, results[index])
		}
	}
}

func TestNestedTimeLimitKeepsTheTighterOne(t *testing.T) {
	expr := mustParse(t, runawayInput(), nil)
	started := time.Now()
	err := Try(func() {
		WithTimeLimit(50*time.Millisecond, func() {
			WithTimeLimit(time.Minute, func() { expr.Collect(nil) })
		})
	})
	if !IsLimitError(err) {
		t.Fatalf("expected a limit error, got %v", err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Errorf("took %v to stop", elapsed)
	}
}

func TestGoroutineIdentityIsDistinctAndStable(t *testing.T) {
	own := goroutineID()
	if own == 0 || own != goroutineID() {
		t.Fatalf("goroutine identity is not stable: %d", own)
	}
	const workers = 32
	seen := make(chan uint64, workers)
	var group sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			seen <- goroutineID()
		}()
	}
	group.Wait()
	close(seen)
	distinct := map[uint64]bool{own: true}
	for id := range seen {
		if id == 0 || distinct[id] {
			t.Errorf("goroutine identity %d is zero or repeated", id)
		}
		distinct[id] = true
	}
}
