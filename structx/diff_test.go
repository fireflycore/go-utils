package structx

import (
	"reflect"
	"testing"
)

func TestDiffStructNullIfEmpty(t *testing.T) {
	type row struct {
		GroupId, ParentId, Name, Remark string
		Enabled                         bool
		Sort                            int
		private                         string
	}
	old := row{GroupId: "group", Name: "test", Remark: "ignore", Enabled: true, Sort: 1, private: "internal"}
	var next row
	want := map[string]any{"GroupId": "", "Name": "", "Enabled": false, "Sort": 0}
	if got := DiffStruct(old, &next, []string{"Remark"}); !reflect.DeepEqual(got, want) {
		t.Fatalf("default changes = %#v, want %#v", got, want)
	}

	want["GroupId"] = nil
	got := DiffStruct(&old, next, []string{"Remark"}, "GroupId", "ParentId", "Remark", "Enabled", "Sort")
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nullable changes = %#v, want %#v", got, want)
	}
}

func TestDiffStructDifferentTypes(t *testing.T) {
	old := struct{ GroupId, ParentId, Code string }{GroupId: "a", ParentId: "b"}
	next := struct{ GroupId, ParentId, Extra string }{GroupId: "c", Extra: "new"}
	want := map[string]any{"GroupId": "c", "ParentId": nil}
	if got := DiffStruct(&old, &next, nil, "GroupId", "ParentId"); !reflect.DeepEqual(got, want) {
		t.Fatalf("changes = %#v, want %#v", got, want)
	}
}
