package utils

import (
	"encoding/json"
	"fmt"
	"github.com/iris-contrib/go.uuid"
	"github.com/rs/xid"
	"gitlab.richmall.com.cn/tool/infra/base"
	"math"
	"reflect"
	"strconv"
	"strings"
)

func IsNil(i interface{}) bool {
	if i == nil {
		return true
	}
	vi := reflect.ValueOf(i)
	if vi.Kind() == reflect.Ptr {
		return vi.IsNil()
	}
	return false
}

type PageInfo struct {
	Pages   int `json:"pages"`
	CurPage int `json:"curpage"`
	OffSet  int `json:"offset"`
	Total   int `json:"total"`
}

func GetPageOffset(page int, pageSize int, count int) PageInfo {
	maxPage := 1.0
	if count > 0 {
		maxPage = math.Ceil(float64(count) / float64(pageSize))
	}
	if maxPage < float64(page) {
		page = int(maxPage)
	}
	offset := (page - 1) * pageSize
	pageInfo := PageInfo{
		Pages:   int(maxPage),
		CurPage: page,
		OffSet:  offset,
		Total:   count}
	return pageInfo
}

// 转key值数组
func TransformKeyArray(val interface{}, key string, isArray bool) map[string]interface{} {
	m := make(map[string]interface{})
	t := reflect.ValueOf(val)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	for i, c := 0, t.Len(); i < c; i++ {
		keyValue := t.Index(i).FieldByName(key).String()
		if isArray {
			if v, ok := m[keyValue]; ok {
				list1 := append(v.([]interface{}), t.Index(i).Interface())
				m[keyValue] = list1
			} else {
				list1 := make([]interface{}, 0, 10)
				list1 = append(list1, t.Index(i).Interface())
				m[keyValue] = list1
			}

		} else {
			m[keyValue] = t.Index(i).Interface()
		}
	}
	return m
}

// 转数组
func TransformArrayList(val interface{}, column string) []string {
	var m []string
	t := reflect.ValueOf(val)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	for i, c := 0, t.Len(); i < c; i++ {
		m = append(m, t.Index(i).FieldByName(column).String())
	}
	return m
}

// 转key对应相关栏位数组
func TransformData(val interface{}, column string, key string) map[string]interface{} {
	m := make(map[string]interface{})
	t := reflect.ValueOf(val)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	for i, c := 0, t.Len(); i < c; i++ {
		keyValue := t.Index(i).FieldByName(key).String()

		if v, ok := m[keyValue]; ok {
			list1 := append(v.([]interface{}), t.Index(i).FieldByName(column).Interface())
			m[keyValue] = list1
		} else {
			list1 := make([]interface{}, 0, 10)
			list1 = append(list1, t.Index(i).FieldByName(column).Interface())
			m[keyValue] = list1
		}
	}
	return m
}

// 将stuct等转为map
func TransformMap(val interface{}) map[string]interface{} {
	m := make(map[string]interface{})
	j, _ := json.Marshal(val)
	json.Unmarshal(j, &m)
	return m
}

// 将[]stuct等转为[]map
func TransformMapList(val interface{}) []map[string]interface{} {
	var list = []map[string]interface{}{}

	t := reflect.ValueOf(val)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	for i, c := 0, t.Len(); i < c; i++ {

		m := make(map[string]interface{})
		j, _ := json.Marshal(t.Index(i).Interface())
		json.Unmarshal(j, &m)

		list = append(list, m)
	}

	//for _, value := range val.([]interface{}) {
	//	m := make(map[string]interface{})
	//	j, _ := json.Marshal(value)
	//	json.Unmarshal(j, &m)
	//	list = append(list, m)
	//}
	return list
}

// 判断字符串数组是否包含字符
func IsContain(items []string, item string) bool {
	for _, eachItem := range items {
		if eachItem == item {
			return true
		}
	}
	return false
}

// 获取列表个数的方法
func ArrayListCount(val interface{}) int {
	var m int = 0
	t := reflect.ValueOf(val)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	for i, c := 0, t.Len(); i < c; i++ {
		m++
	}
	return m
}

func NewUuid() string {
	return strings.Replace(uuid.Must(uuid.NewV4()).String(), "-", "", -1)
}

func NewSonyId() string {
	id, err := base.SonyId.NextID()
	if err != nil {
	}
	return strconv.FormatUint(id, 10)
}
func NewXid() string {
	id := xid.New()
	return id.String()
}

func CalculationPercent(num float64, pre float64) float64 {
	value, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", num*pre/100), 64)
	return value
}

func Round(value float64, n int) float64 {
	floatStr := fmt.Sprintf("%."+strconv.Itoa(n)+"f", value)
	inst, _ := strconv.ParseFloat(floatStr, 64)
	return inst
}

// 获取指针
func GetPtr(val interface{}) interface{} {
	t := reflect.TypeOf(val)
	v := reflect.New(t)
	v.Elem().Set(reflect.ValueOf(val))
	return v.Interface()
}
