package utils

import (
	"gitlab.richmall.com.cn/tool/infra/common"
	"reflect"
)

// InArray in_array()
// haystack supported types: slice, array or map
func InArray(needle interface{}, haystack interface{}) bool {
	val := reflect.ValueOf(haystack)
	switch val.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < val.Len(); i++ {
			if reflect.DeepEqual(needle, val.Index(i).Interface()) {
				return true
			}
		}
	case reflect.Map:
		for _, k := range val.MapKeys() {
			if reflect.DeepEqual(needle, val.MapIndex(k).Interface()) {
				return true
			}
		}
	default:
		panic("haystack: haystack type muset be slice, array or map")
	}

	return false
}

func InArrayIndex(needle interface{}, haystack interface{}) int {
	val := reflect.ValueOf(haystack)
	switch val.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < val.Len(); i++ {
			if reflect.DeepEqual(needle, val.Index(i).Interface()) {
				return i
			}
		}
	default:
		panic("haystack: haystack type muset be slice, array or map")
	}
	return -1
}

// 获取float中最小值
func MinFloat(value []float64) float64 {
	minValue := value[0]
	for i := 1; i < len(value); i++ {
		if value[i] < minValue {
			minValue = value[i]
		}
	}
	return minValue
}

func MaxFloat(value []float64) float64 {
	maxValue := value[0]
	for i := 1; i < len(value); i++ {
		if value[i] > maxValue {
			maxValue = value[i]
		}
	}
	return maxValue
}

func NotEmptyValue(value ...string) string {
	var val string
	for _, v := range value {
		if v != "" && v != common.DefaulId {
			val = v
			break
		}
	}
	return val
}
