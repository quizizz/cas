package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/quizizz/cas"
	"github.com/quizizz/cas/grading"
)

const usage = `usage:
  cas parse <expr>
  cas print|repr|tex <expr>
  cas simplify|expand|factor|collect|normalize <expr>
  cas eval <expr> [name=value ...]
  cas compare <expr> <expr> [form] [simplify]
  cas grade <answer> <key> [degree] [exact]
  cas unit <text>`

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

func parse(input string) cas.Expr {
	expr, err := cas.Parse(input, nil)
	if err != nil {
		fail("parse error at column " + err.(*cas.Error).Message)
	}
	return expr
}

func show(expr cas.Expr) {
	fmt.Println("print:", expr.Print())
	fmt.Println("repr: ", expr.Repr())
	fmt.Println("tex:  ", expr.Tex())
}

func run(args []string) {
	if len(args) < 2 {
		fail(usage)
	}
	command, input := args[0], args[1]
	switch command {
	case "parse":
		show(parse(input))
	case "print":
		fmt.Println(parse(input).Print())
	case "repr":
		fmt.Println(parse(input).Repr())
	case "tex":
		fmt.Println(parse(input).Tex())
	case "simplify":
		show(parse(input).Simplify(nil))
	case "expand":
		show(parse(input).Expand())
	case "factor":
		show(parse(input).Factor(nil))
	case "collect":
		show(parse(input).Collect(nil))
	case "normalize":
		show(parse(input).Normalize())
	case "eval":
		vars := cas.Vars{}
		for _, assignment := range args[2:] {
			parts := strings.SplitN(assignment, "=", 2)
			if len(parts) != 2 {
				fail("expected name=value, got " + assignment)
			}
			value, err := strconv.ParseFloat(parts[1], 64)
			if err != nil {
				fail("bad value in " + assignment)
			}
			vars[parts[0]] = value
		}
		fmt.Println(parse(input).Eval(vars, nil))
	case "compare":
		if len(args) < 3 {
			fail(usage)
		}
		options := &cas.CompareOptions{}
		for _, flag := range args[3:] {
			switch flag {
			case "form":
				options.Form = true
			case "simplify":
				options.Simplify = true
			default:
				fail("unknown compare option " + flag)
			}
		}
		result, err := cas.Compare(parse(input), parse(args[2]), options)
		if err != nil {
			fail(err.Error())
		}
		fmt.Println("equal:", result.Equal)
		if result.Message != "" {
			fmt.Println("message:", result.Message)
		}
	case "grade":
		if len(args) < 3 {
			fail(usage)
		}
		response := grading.NewObject().Set("value", input)
		math := grading.NewObject().Set("latex", []interface{}{args[2]})
		matcher := "equivalence"
		for _, flag := range args[3:] {
			switch flag {
			case "degree":
				response.Set("meta", grading.NewObject().Set("angleMode", "degree"))
				math.Set("meta", grading.NewObject().Set("angleMode", "degree"))
			case "exact":
				matcher = "exact"
			default:
				fail("unknown grade option " + flag)
			}
		}
		result, err := grading.EvaluateEquation(response, grading.NewObject().Set("math", math), matcher)
		if err != nil {
			fail(err.Error())
		}
		fmt.Println("correct:", result.Correct)
		for _, message := range result.Errors {
			fmt.Println("error:", message)
		}
	case "unit":
		result, err := cas.UnitParse(input)
		if err != nil {
			fail(err.Error())
		}
		fmt.Println("type:", result.Type)
		fmt.Println("unit:", result.Unit.Print())
		if result.Expr != nil {
			fmt.Println("coefficient:", result.Coefficient)
			fmt.Println("expr:", result.Expr.Print())
		}
	default:
		fail(usage)
	}
}

func main() {
	if err := cas.Try(func() { run(os.Args[1:]) }); err != nil {
		fail(err.Error())
	}
}
