package main

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/quizizz/cas/grading"
	"go.mongodb.org/mongo-driver/bson"
)

type outcome struct {
	Result string
	Error  string
	HasErr bool
}

func fromBSON(value bson.RawValue) interface{} {
	switch value.Type {
	case 0:
		return grading.Undefined
	case bson.TypeNull:
		return nil
	case bson.TypeUndefined:
		return grading.Undefined
	case bson.TypeString:
		return value.StringValue()
	case bson.TypeBoolean:
		return value.Boolean()
	case bson.TypeDouble:
		return value.Double()
	case bson.TypeInt32:
		return float64(value.Int32())
	case bson.TypeInt64:
		return float64(value.Int64())
	case bson.TypeArray:
		items, err := value.Array().Values()
		if err != nil {
			return grading.NewOpaque()
		}
		list := make([]interface{}, len(items))
		for i, item := range items {
			list[i] = fromBSON(item)
		}
		return list
	case bson.TypeEmbeddedDocument:
		return documentValue(value.Document())
	}
	return grading.NewOpaque()
}

func documentValue(document bson.Raw) *grading.Object {
	elements, err := document.Elements()
	if err != nil {
		return grading.NewOpaque()
	}
	result := grading.NewObject()
	for _, element := range elements {
		result.Set(element.Key(), fromBSON(element.Value()))
	}
	return result
}

func field(value *grading.Object, key string) interface{} {
	if found, ok := value.Get(key); ok {
		return found
	}
	return grading.Undefined
}

func isNullish(value interface{}) bool {
	return value == nil || value == grading.Undefined
}

func truthy(value interface{}) bool {
	switch typed := value.(type) {
	case nil:
		return false
	case bool:
		return typed
	case float64:
		return typed != 0 && !math.IsNaN(typed)
	case string:
		return typed != ""
	}
	return value != grading.Undefined
}

func positive(value interface{}) bool {
	switch typed := value.(type) {
	case float64:
		return typed > 0
	case bool:
		return typed
	case string:
		number, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return err == nil && number > 0
	}
	return false
}

func sliceUTF16(text string, limit int) string {
	units := utf16.Encode([]rune(text))
	if len(units) <= limit {
		return text
	}
	return string(utf16.Decode(units[:limit]))
}

func inferGraphType(value interface{}) string {
	if list, ok := value.([]interface{}); ok && len(list) > 0 {
		if first, ok := list[0].(*grading.Object); ok {
			if _, has := first.Get("plots"); has {
				return "GraphicalObject"
			}
		}
	}
	return "PlotObject"
}

func outcomeOf(result grading.Result, err error) outcome {
	if err != nil {
		failure, ok := err.(*grading.Error)
		if !ok {
			return outcome{Result: "INTERNAL", Error: err.Error(), HasErr: true}
		}
		switch failure.Kind {
		case grading.Thrown:
			return outcome{Result: "THROW", Error: sliceUTF16(failure.Message, 200), HasErr: true}
		case grading.Unsupported:
			return outcome{Result: "UNSUPPORTED", Error: failure.Message, HasErr: true}
		case grading.LimitExceeded:
			return outcome{Result: "LIMIT", Error: failure.Message, HasErr: true}
		}
		return outcome{Result: "INTERNAL", Error: failure.Message, HasErr: true}
	}
	label := "INCORRECT"
	if result.Correct {
		label = "CORRECT"
	}
	if len(result.Errors) > 0 && result.Errors[0] != "" {
		return outcome{Result: label, Error: result.Errors[0], HasErr: true}
	}
	return outcome{Result: label}
}

func evaluate(evaluator grading.Evaluator, question *grading.Object, answerCount, answer, answerMeta interface{}) outcome {
	hasAnswer := truthy(answerCount) && positive(answerCount)

	if field(question, "type") == "EQUATION" {
		correctAnswer := field(question, "answerOption")
		if !truthy(correctAnswer) {
			correctAnswer = grading.NewObject()
		}
		var matcher interface{} = "equivalence"
		if option, ok := correctAnswer.(*grading.Object); ok {
			if chosen := field(option, "matcher"); !isNullish(chosen) {
				matcher = chosen
			}
		}
		responseValue := grading.Undefined
		if hasAnswer {
			responseValue = grading.NewObject().Set("value", answer).Set("meta", answerMeta)
		}
		return outcomeOf(evaluator.EvaluateEquation(responseValue, correctAnswer, matcher))
	}

	responseAnswer := []interface{}{}
	if hasAnswer {
		responseAnswer = append(responseAnswer, grading.NewObject().Set("type", inferGraphType(answer)).Set("value", answer))
	}
	questionAnswer := field(question, "answer")
	if !truthy(questionAnswer) {
		questionAnswer = []interface{}{}
	}
	structure := grading.NewObject().
		Set("graphs", field(question, "graphs")).
		Set("settings", grading.NewObject().Set("graphData", field(question, "graphData")))
	return outcomeOf(evaluator.EvaluateGraphing(responseAnswer, questionAnswer, structure))
}
