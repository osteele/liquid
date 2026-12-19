package expressions

import (
	"reflect"
	"strings"

	"github.com/osteele/liquid/values"
)

// Only a bare identifier used with == or != can be a comparison
// keyword. Keep the normal evaluator for properties, filters and output.
type operand struct {
	eval valueFn
	test func(any) bool
}

func identifierOperand(name string) operand {
	op := operand{eval: func(ctx Context) values.Value { return values.ValueOf(ctx.Get(name)) }}
	switch name {
	case "blank":
		op.test = isBlank
	case "empty":
		op.test = isEmpty
	}
	return op
}

func makeEqualityExpr(a, b operand, negate bool) valueFn {
	return func(ctx Context) values.Value {
		var equal bool
		switch {
		case a.test != nil:
			equal = b.test == nil && a.test(b.eval(ctx).Interface())
		case b.test != nil:
			equal = b.test(a.eval(ctx).Interface())
		default:
			equal = a.eval(ctx).Equal(b.eval(ctx))
		}
		return values.ValueOf(equal != negate)
	}
}

func isBlank(v any) bool {
	r := reflect.ValueOf(v)
	if r.Kind() == reflect.String {
		// Liquid uses Ruby's \s, which matches ASCII whitespace.
		return strings.Trim(r.String(), " \t\r\n\f\v") == ""
	}
	return v == nil || values.IsEmpty(v)
}

func isEmpty(v any) bool {
	// The default filter treats false as empty, but the literal does not.
	return reflect.ValueOf(v).Kind() != reflect.Bool && values.IsEmpty(v)
}

func makeRangeExpr(startFn, endFn func(Context) values.Value) func(Context) values.Value {
	return func(ctx Context) values.Value {
		a := startFn(ctx).Int()
		b := endFn(ctx).Int()

		return values.ValueOf(values.NewRange(a, b))
	}
}

func makeContainsExpr(e1, e2 func(Context) values.Value) func(Context) values.Value {
	return func(ctx Context) values.Value {
		return values.ValueOf(e1(ctx).Contains(e2(ctx)))
	}
}

// filterArgs holds both positional and keyword arguments for a filter.
type filterArgs struct {
	positional []valueFn
	keyword    []keywordArg
}

// keywordArg represents a named argument (e.g., allow_false: true).
type keywordArg struct {
	name string
	val  valueFn
}

func makeFilter(fn valueFn, name string, args *filterArgs) valueFn {
	return func(ctx Context) values.Value {
		result, err := ctx.ApplyFilter(name, fn, args)
		if err != nil {
			panic(FilterError{
				FilterName: name,
				Err:        err,
			})
		}

		return values.ValueOf(result)
	}
}

func makeIndexExpr(sequenceFn, indexFn func(Context) values.Value) func(Context) values.Value {
	return func(ctx Context) values.Value {
		index := indexFn(ctx)
		value := sequenceFn(ctx).IndexValue(index)
		if strictVariables(ctx) && values.IsUndefined(value) {
			panic(InterpreterError("undefined variable"))
		}

		return value
	}
}

func makeObjectPropertyExpr(objFn func(Context) values.Value, name string) func(Context) values.Value {
	index := values.ValueOf(name)

	return func(ctx Context) values.Value {
		value := objFn(ctx).PropertyValue(index)
		if strictVariables(ctx) && values.IsUndefined(value) {
			panic(InterpreterError("undefined variable"))
		}

		return value
	}
}
