package commonutils

import "fmt"

// InterfaceSliceToString 将接口切片转换为字符串
func InterfaceSliceToString(slice []string) string {
	var result string
	for i, v := range slice {
		if i > 0 {
			result += ", "
		}
		result += fmt.Sprintf("%v", v)
	}
	return result
}
