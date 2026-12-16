package cas

import (
	"encoding/json"
	"os"
	"sync"
	"testing"
)

func concurrencyFingerprint(input string) string {
	result := ""
	err := Try(func() {
		expr, parseErr := Parse(input, nil)
		if parseErr != nil {
			result = "error:" + parseErr.Error()
			return
		}
		simplified := expr.Simplify(nil)
		if _, compareErr := Compare(expr, simplified, &CompareOptions{Form: true}); compareErr != nil {
			panic(compareErr)
		}
		result = expr.Repr() + "|" + expr.Tex() + "|" + simplified.Print() + "|" + expr.Expand().Print() + "|" + expr.Factor(nil).Print()
	})
	if err != nil {
		return "panic:" + err.Error()
	}
	return result
}

func TestConcurrentUse(t *testing.T) {
	data, err := os.ReadFile("testdata/kas_test_inputs.json")
	if err != nil {
		t.Fatalf("corpus not available: %v", err)
	}
	var inputs []string
	if err := json.Unmarshal(data, &inputs); err != nil {
		t.Fatalf("bad corpus: %v", err)
	}
	if testing.Short() {
		inputs = inputs[:200]
	}
	expected := make([]string, len(inputs))
	for i, input := range inputs {
		expected[i] = concurrencyFingerprint(input)
	}
	const workers = 8
	var group sync.WaitGroup
	failures := make(chan string, workers)
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func(offset int) {
			defer group.Done()
			for step := range inputs {
				index := (step*7 + offset*131) % len(inputs)
				if actual := concurrencyFingerprint(inputs[index]); actual != expected[index] {
					select {
					case failures <- inputs[index] + ": " + actual + " != " + expected[index]:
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
		t.Errorf("concurrent result differs: %s", failure)
	}
}
