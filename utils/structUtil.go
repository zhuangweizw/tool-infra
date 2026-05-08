package utils

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"unicode"
)

// StructCopy copy the exported value of a struct to a likely struct , with reflect.
func StructCopy(src, dst interface{}) error {
	srcV, err := srcFilter(src)
	if err != nil {
		return err
	}
	dstV, err := dstFilter(dst)
	if err != nil {
		return err
	}
	srcKeys := make(map[string]bool)
	for i := 0; i < srcV.NumField(); i++ {
		srcKeys[srcV.Type().Field(i).Name] = true
	}
	for i := 0; i < dstV.Elem().NumField(); i++ {
		fName := dstV.Elem().Type().Field(i).Name
		if _, ok := srcKeys[fName]; ok {
			v := srcV.FieldByName(dstV.Elem().Type().Field(i).Name)
			if v.CanInterface() {
				dstV.Elem().Field(i).Set(v)
			}
		}
	}

	return nil
}

func srcFilter(src interface{}) (reflect.Value, error) {
	v := reflect.ValueOf(src)
	if v.Type().Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return reflect.Zero(v.Type()), errors.New("src type error: not a struct or a pointer to struct")
	}
	return v, nil
}

func dstFilter(src interface{}) (reflect.Value, error) {
	v := reflect.ValueOf(src)
	if v.Type().Kind() != reflect.Ptr {
		return reflect.Zero(v.Type()), errors.New("src type error: not a pointer to struct")
	}
	if v.Elem().Kind() != reflect.Struct {
		return reflect.Zero(v.Type()), errors.New("src type error: not point to struct")
	}
	return v, nil
}

// Copy 通用结构体拷贝方法
func StructFieldCopy(src, dst interface{}) error {
	srcVal := reflect.ValueOf(src)
	dstVal := reflect.ValueOf(dst)

	if dstVal.Kind() != reflect.Ptr || dstVal.IsNil() {
		return errors.New("dst must be a non-nil pointer")
	}

	dstVal = dstVal.Elem()
	if dstVal.Kind() != reflect.Struct {
		return errors.New("dst must point to a struct")
	}

	return copyStruct(srcVal, dstVal)
}

func copyStruct(src, dst reflect.Value) error {
	if src.Kind() == reflect.Ptr {
		if src.IsNil() {
			return nil
		}
		src = src.Elem()
	}

	if src.Kind() != reflect.Struct {
		return fmt.Errorf("src type %s is not struct", src.Type())
	}

	srcType := src.Type()
	dstType := dst.Type()

	// 创建源字段名映射（标准化后的名称）
	srcFieldMap := make(map[string]int)
	for i := 0; i < srcType.NumField(); i++ {
		name := normalizeName(srcType.Field(i).Name)
		srcFieldMap[name] = i
	}

	for i := 0; i < dstType.NumField(); i++ {
		dstField := dstType.Field(i)
		if !dst.Field(i).CanSet() {
			continue
		}

		// 查找匹配的源字段
		normalizedName := normalizeName(dstField.Name)
		srcIndex, exists := srcFieldMap[normalizedName]
		if !exists {
			continue
		}

		srcField := srcType.Field(srcIndex)
		srcValue := src.Field(srcIndex)
		dstValue := dst.Field(i)

		// 处理嵌套结构体
		if srcField.Type.Kind() == reflect.Struct && dstField.Type.Kind() == reflect.Struct {
			if err := copyStruct(srcValue, dstValue); err != nil {
				return fmt.Errorf("field %s: %w", dstField.Name, err)
			}
			continue
		}

		// 处理指针嵌套结构体
		if isPointerToStruct(srcField.Type) && isPointerToStruct(dstField.Type) {
			if srcValue.IsNil() {
				continue
			}
			if dstValue.IsNil() {
				dstValue.Set(reflect.New(dstValue.Type().Elem()))
			}
			if err := copyStruct(srcValue.Elem(), dstValue.Elem()); err != nil {
				return fmt.Errorf("field %s: %w", dstField.Name, err)
			}
			continue
		}

		// 类型兼容性检查
		if !srcValue.Type().ConvertibleTo(dstValue.Type()) {
			return fmt.Errorf("field %s: incompatible types (%s -> %s)",
				dstField.Name, srcValue.Type(), dstValue.Type())
		}

		// 执行赋值
		dstValue.Set(srcValue.Convert(dstValue.Type()))
	}

	return nil
}

// 标准化字段名（小写+移除分隔符）
func normalizeName(name string) string {
	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// 检查是否为指向结构体的指针
func isPointerToStruct(t reflect.Type) bool {
	return t.Kind() == reflect.Ptr && t.Elem().Kind() == reflect.Struct
}
