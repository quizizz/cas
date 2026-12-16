package grading

import (
	"fmt"
	"time"

	"github.com/quizizz/cas"
)

type ErrorKind int

const (
	Thrown ErrorKind = iota + 1
	Unsupported
	LimitExceeded
	Internal
)

func (k ErrorKind) String() string {
	switch k {
	case Thrown:
		return "thrown"
	case Unsupported:
		return "unsupported"
	case LimitExceeded:
		return "limit exceeded"
	case Internal:
		return "internal"
	}
	return "unknown"
}

type Error struct {
	Kind    ErrorKind
	Message string
}

func (e *Error) Error() string {
	return "grading: " + e.Kind.String() + ": " + e.Message
}

type Result struct {
	Correct bool
	Errors  []string
}

const (
	DefaultMaxInputLength = 4096
	DefaultTimeLimit      = time.Second
)

type Evaluator struct {
	MaxInputLength int
	TimeLimit      time.Duration
}

func (e Evaluator) limit() int {
	if e.MaxInputLength == 0 {
		return DefaultMaxInputLength
	}
	return e.MaxInputLength
}

func (e Evaluator) timeLimit() time.Duration {
	if e.TimeLimit == 0 {
		return DefaultTimeLimit
	}
	return e.TimeLimit
}

func classify(recovered interface{}) *Error {
	switch typed := recovered.(type) {
	case *thrown:
		return &Error{Kind: Thrown, Message: typed.message}
	case *unsupported:
		return &Error{Kind: Unsupported, Message: typed.reason}
	case *limitExceeded:
		return &Error{Kind: LimitExceeded, Message: typed.message}
	case *internalFailure:
		return &Error{Kind: Internal, Message: typed.message}
	case *cas.Error:
		if typed.Name == "InternalError" {
			return &Error{Kind: Internal, Message: typed.Message}
		}
		if typed.Name == cas.LimitErrorName {
			return &Error{Kind: LimitExceeded, Message: typed.Message}
		}
		message := typed.Message
		if message == "" {
			message = typed.Name
		}
		if message == "" {
			message = "Error"
		}
		return &Error{Kind: Thrown, Message: message}
	case error:
		return &Error{Kind: Internal, Message: typed.Error()}
	}
	return &Error{Kind: Internal, Message: fmt.Sprint(recovered)}
}

func (e Evaluator) run(action func(tr *session) bool) (result Result, err error) {
	tr := &session{maxLength: e.limit()}
	defer func() {
		if recovered := recover(); recovered != nil {
			result = Result{Errors: tr.errors}
			err = classify(recovered)
		}
	}()
	correct := false
	cas.WithTimeLimit(e.timeLimit(), func() { correct = action(tr) })
	return Result{Correct: correct, Errors: tr.errors}, nil
}

func (e Evaluator) EvaluateEquation(responseValue, correctAnswer, matcher interface{}) (Result, error) {
	return e.run(func(tr *session) bool {
		chosen := normalize(matcher)
		if _, missing := chosen.(undefinedValue); missing {
			chosen = "equivalence"
		}
		return evaluateEquationResponse(tr, normalize(responseValue), normalize(correctAnswer), chosen)
	})
}

func (e Evaluator) EvaluateGraphing(responseAnswer, answer, structure interface{}) (Result, error) {
	return e.run(func(tr *session) bool {
		return evaluateGraphingQuestion(tr, normalize(responseAnswer), normalize(answer), normalize(structure))
	})
}

func EvaluateEquation(responseValue, correctAnswer, matcher interface{}) (Result, error) {
	return Evaluator{}.EvaluateEquation(responseValue, correctAnswer, matcher)
}

func EvaluateGraphing(responseAnswer, answer, structure interface{}) (Result, error) {
	return Evaluator{}.EvaluateGraphing(responseAnswer, answer, structure)
}
