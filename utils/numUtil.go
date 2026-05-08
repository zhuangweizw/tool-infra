package utils

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
)

// 大数值数据转换
func NumTransform(num float64, dec int) string {
	n := ""
	decStr := NumberToString(dec)
	decStr = "%." + decStr + "f"
	if math.Abs(num) >= 100000000 {
		// n = Number((n / 100000000).toFixed(2)).toLocaleString() + '亿'
		n = fmt.Sprintf(decStr, num/100000000) + "亿"
	} else if math.Abs(num) >= 10000 {
		n = fmt.Sprintf(decStr, num/10000) + "万"
	} else {
		n = fmt.Sprintf(decStr, num)
	}
	// 给数据加上千分号
	return n
}

// 数字
var chnNumChar = [10]string{"零", "一", "二", "三", "四", "五", "六", "七", "八", "九"}

//权位
var chnUnitSection = [4]string{"", "万", "亿", "万亿"}

// 数字权位
var chnUnitChar = [4]string{"", "十", "百", "千"}
// 阿拉伯数字转汉字
func NumberToChinese(num int64) (numStr string) {
	var unitPos = 0
	var needZero = false

	for num > 0 { //小于零特殊处理
		section := num % 10000 // 已万为小结处理
		if needZero {
			numStr = chnNumChar[0] + numStr
		}
		strIns := sectionToChinese(section)
		if section != 0 {
			strIns += chnUnitSection[unitPos]
		} else {
			strIns += chnUnitSection[0]
		}
		numStr = strIns + numStr
		/*千位是 0 需要在下一个 section 补零*/
		needZero = (section < 1000) && (section > 0)
		num = num / 10000
		unitPos++
	}
	return
}

func sectionToChinese(section int64) (chnStr string) {
	var strIns string
	var unitPos = 0
	var zero = true
	for section > 0 {
		var v = section % 10
		if v == 0 {
			if !zero {
				zero = true /*需要补，zero 的作用是确保对连续的多个，只补一个中文零*/
				chnStr = chnNumChar[v] + chnStr
			}
		} else {
			zero = false                   //至少有一个数字不是
			strIns = chnNumChar[v]         //此位对应的中文数字
			strIns += chnUnitChar[unitPos] //此位对应的中文权位
			chnStr = strIns + chnStr
		}
		unitPos++ //移位
		section = section / 10
	}
	return
}

//任意类型转float64
func InterfaceToFloat64(value interface{}) (float64, error) {
	var (
		num float64
		err error
	)
	switch value.(type) {
	case string:
		num, err = strconv.ParseFloat(value.(string), 64)
	case float64:
		num = value.(float64)
	case float32:
		num = float64(value.(float32))
	case int:
		num = float64(value.(int))
	case uint:
		num = float64(value.(uint))
	case int8:
		num = float64(value.(int8))
	case uint8:
		num = float64(value.(uint8))
	case int16:
		num = float64(value.(int16))
	case uint16:
		num = float64(value.(uint16))
	case int32:
		num = float64(value.(int32))
	case uint32:
		num = float64(value.(uint32))
	case int64:
		num = float64(value.(int64))
	case uint64:
		num = float64(value.(int64))
	case []byte:
		num = float64(binary.LittleEndian.Uint64(value.([]byte)))
	default:
		err = fmt.Errorf("未知数据类型")
	}
	return num, err
}

//布尔值转int(0和1)
func BoolToInt(value bool) int {
	if value {
		return 1
	} else {
		return 0
	}
}