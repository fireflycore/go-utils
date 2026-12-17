package structx

import (
	"reflect"
	"slices"
)

// DiffStruct 比较两个结构体或其指针的同名导出字段，跳过 ignore 中的字段。
// nullIfEmpty 按 Go 字段名指定可空字段，仅当这些字段变为空字符串时返回 nil。
func DiffStruct[O any, N any](old O, new N, ignore []string, nullIfEmpty ...string) map[string]interface{} {
	ro := reflect.Indirect(reflect.ValueOf(old))
	rn := reflect.Indirect(reflect.ValueOf(new))
	if ro.Kind() != reflect.Struct || rn.Kind() != reflect.Struct {
		return nil
	}

	variant := make(map[string]interface{})

	for i := 0; i < rn.NumField(); i++ {
		field := rn.Type().Field(i)
		if !field.IsExported() || slices.Contains(ignore, field.Name) {
			continue
		}

		prev := ro.FieldByName(field.Name)
		next := rn.Field(i)
		if !prev.IsValid() || reflect.DeepEqual(prev.Interface(), next.Interface()) {
			continue
		}
		if next.Kind() == reflect.String && next.Len() == 0 && slices.Contains(nullIfEmpty, field.Name) {
			variant[field.Name] = nil
		} else {
			variant[field.Name] = next.Interface()
		}
	}

	return variant
}
