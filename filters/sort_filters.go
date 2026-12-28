package filters

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/osteele/liquid/values"
)

func sortFilter(array []any, key any) []any {
	result := make([]any, len(array))
	copy(result, array)

	if key == nil {
		values.Sort(result)
	} else {
		values.SortByProperty(result, fmt.Sprint(key), true)
	}

	return result
}

// sortNaturalFilter sorts case-insensitively by string value. Like Shopify
// Liquid, it puts nil values and maps without the key last.
func sortNaturalFilter(array []any, key any) any {
	result := make([]any, len(array))
	copy(result, array)

	value := func(item any) any {
		if key == nil {
			return item
		}

		rv := reflect.ValueOf(values.ToLiquid(item))
		if rv.Kind() != reflect.Map || rv.Type().Key().Kind() != reflect.String {
			return nil
		}

		ev := rv.MapIndex(reflect.ValueOf(fmt.Sprint(key)).Convert(rv.Type().Key()))
		if !ev.IsValid() {
			return nil
		}

		return ev.Interface()
	}

	sort.SliceStable(result, func(i, j int) bool {
		a, b := value(result[i]), value(result[j])
		if a == nil || b == nil {
			return a != nil
		}

		return strings.ToLower(fmt.Sprint(a)) < strings.ToLower(fmt.Sprint(b))
	})

	return result
}
