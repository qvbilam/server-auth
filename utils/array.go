package utils

import (
	"fmt"
	"golang.org/x/exp/constraints"
	"reflect"
	"strings"
)

func InArray[T comparable](value T, slice []T) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

func ArrayUnique[T constraints.Ordered](slice []T) []T {
	seen := make(map[T]struct{})
	result := []T{}
	for _, v := range slice {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}

func ArrayImplode[T constraints.Ordered](delimiter string, slice []T) string {
	strSlice := make([]string, len(slice))
	for i, val := range slice {
		strSlice[i] = fmt.Sprintf("%v", val)
	}
	return strings.Join(strSlice, ",")
}

func ArrayColumnToMap(slice interface{}, columnKey, indexKey string) (map[interface{}]interface{}, error) {
	result := make(map[interface{}]interface{})
	val := reflect.ValueOf(slice)

	if val.Kind() != reflect.Slice {
		return nil, fmt.Errorf("input is not a slice")
	}

	for i := 0; i < val.Len(); i++ {
		elem := val.Index(i)
		if elem.Kind() == reflect.Ptr {
			elem = elem.Elem()
		}

		if elem.Kind() != reflect.Struct {
			return nil, fmt.Errorf("slice element is not struct")
		}

		indexField := elem.FieldByName(indexKey)
		columnField := elem.FieldByName(columnKey)

		if !indexField.IsValid() || !columnField.IsValid() {
			return nil, fmt.Errorf("field not found")
		}

		result[indexField.Interface()] = columnField.Interface()
	}

	return result, nil
}

// ArraySum 数组求和
func ArraySum[T any](arr []T) (int64, error) {
	var sum int64

	for _, v := range arr {
		val := reflect.ValueOf(v)
		switch val.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			sum += val.Int()
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			sum += int64(val.Uint())
		case reflect.Float32, reflect.Float64:
			sum += int64(val.Float())
		default:
			return 0, fmt.Errorf("sum unsupported type: %v", val.Kind())
		}
	}

	return sum, nil
}

// ArrayReverse 数组反转
func ArrayReverse[T any](s []T) []T {
	reversed := make([]T, len(s))

	for i := 0; i < len(s); i++ {
		reversed[i] = s[len(s)-1-i]
	}

	return reversed
}
