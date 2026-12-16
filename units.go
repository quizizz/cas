package cas

import (
	"strings"
	"sync"
)

type derivedUnitDefinition struct {
	name       string
	definition string
	prefixes   bool
}

type derivedUnit struct {
	conversion Expr
	prefixes   bool
}

type siPrefix struct {
	name  string
	value Expr
}

type unitTables struct {
	base     map[string]Expr
	prefixes []siPrefix
	derived  map[string]derivedUnit
}

var (
	unitTablesOnce  sync.Once
	unitTablesValue *unitTables
)

func tenToThe(exponent float64) Expr {
	return newPow(newInt(10), newInt(exponent))
}

func units() *unitTables {
	unitTablesOnce.Do(func() {
		tables := &unitTables{
			base:    map[string]Expr{},
			derived: map[string]derivedUnit{},
		}
		for _, name := range []string{"m", "g", "s", "A", "K", "mol", "cd"} {
			tables.base[name] = newUnit(name)
		}
		tables.prefixes = []siPrefix{
			{"a", tenToThe(-18)},
			{"f", tenToThe(-15)},
			{"p", tenToThe(-12)},
			{"n", tenToThe(-9)},
			{"u", tenToThe(-6)},
			{"m", tenToThe(-3)},
			{"c", tenToThe(-2)},
			{"d", tenToThe(-1)},
			{"da", newInt(10)},
			{"h", tenToThe(2)},
			{"k", tenToThe(3)},
			{"M", tenToThe(6)},
			{"G", tenToThe(9)},
			{"T", tenToThe(12)},
			{"P", tenToThe(15)},
			{"E", tenToThe(18)},
			{"hella", tenToThe(27)},
		}
		for _, definition := range derivedUnitDefinitions {
			tables.derived[definition.name] = makeAlias(definition.definition, definition.prefixes)
		}
		unitTablesValue = tables
	})
	return unitTablesValue
}

func jsTrim(s string) string {
	return strings.TrimFunc(s, jsIsWhitespace)
}

func makeAlias(definition string, prefixes bool) derivedUnit {
	splits := strings.Split(definition, "|")
	coefficientText := jsTrim(splits[0])
	unitsText := jsTrim(splits[1])

	coefficient := numOne
	if coefficientText != "" {
		parsed, err := parseInternal(coefficientText, nil)
		if err != nil {
			coefficient = junkUndefinedValue
		} else {
			coefficient = parsed
		}
	}

	parts := strings.Split(unitsText, "/")
	terms := []Expr{coefficient}

	if parts[0] != "" {
		for _, name := range strings.Split(parts[0], " ") {
			if name != "" {
				terms = append(terms, newUnit(name))
			}
		}
	}

	if len(parts) > 1 && parts[1] != "" {
		for _, name := range strings.Split(parts[1], " ") {
			if name != "" {
				terms = append(terms, newPow(newUnit(name), numDiv))
			}
		}
	}

	return derivedUnit{conversion: newMulList(terms), prefixes: prefixes}
}

func unprefixify(name string) Expr {
	tables := units()
	if _, ok := tables.base[name]; ok {
		return newUnit(name)
	}
	if _, ok := tables.derived[name]; ok {
		return newUnit(name)
	}

	for _, prefix := range tables.prefixes {
		if !strings.HasPrefix(name, prefix.name) {
			continue
		}
		base := strings.TrimPrefix(name, prefix.name)
		_, isBase := tables.base[base]
		derived, isDerived := tables.derived[base]
		if isBase || (isDerived && derived.prefixes) {
			return newMul(prefix.value, newUnit(base))
		}
		throwError(base + " does not allow prefixes")
	}

	return newUnit(name)
}

type UnitParseResult struct {
	Unit        Expr
	Expr        Expr
	Coefficient string
	Type        string
}

type unitSpec struct {
	name string
	pow  jsValue
}

type unitSpecs struct {
	num      []unitSpec
	denom    []unitSpec
	hasDenom bool
}

type unitParseOutput struct {
	kind      string
	magnitude string
	unit      unitSpecs
}

func unitParseInternal(input string) *UnitParseResult {
	output := runUnitParser(input)

	var unitArray []Expr
	for _, spec := range output.unit.num {
		unitArray = append(unitArray, newPow(unprefixify(spec.name), newIntValue(spec.pow)))
	}
	for _, spec := range output.unit.denom {
		unitArray = append(unitArray, newPow(unprefixify(spec.name), newInt(-1*spec.pow.toNumber())))
	}

	unit := newMulList(concatTerms(unitArray)).flatten()

	if output.kind == "unitMagnitude" {
		coefficients := concatTerms([]Expr{newFloat(jsStringToNumber(output.magnitude))}, unitArray...)
		return &UnitParseResult{
			Unit:        unit,
			Expr:        newMulList(coefficients),
			Coefficient: output.magnitude,
			Type:        output.kind,
		}
	}
	return &UnitParseResult{Unit: unit, Type: output.kind}
}
