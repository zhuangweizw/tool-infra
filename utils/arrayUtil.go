package utils

import "sort"
/*
 * 判断字符是否存在数组中
 * target 目标对象
 * strArray 数组
 * isSort 是否要排序
 */
func InStringArray(target string, strArray *[]string, isSort bool) bool {
	if isSort {
		sort.Strings(*strArray)
	}
	index := sort.SearchStrings(*strArray, target)
	if index < len(*strArray) && (*strArray)[index] == target {
		return true
	}
	return false
}
