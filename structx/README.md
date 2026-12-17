# Structx (结构体扩展)

提供结构体转换与比较工具。

## API

### StructConvert

- **签名**: `func StructConvert[S any, T any](source *S, target *T) error`
- **描述**: 通过 JSON 序列化/反序列化实现结构体之间的转换。
- **警告**: 性能较低，仅适用于非关键路径。建议高性能场景使用专门的转换库。

### DiffStruct

```go
func DiffStruct[O any, N any](old O, new N, ignore []string, nullIfEmpty ...string) map[string]interface{}
```

比较两个结构体或其指针的同名导出字段，返回发生变更的字段名及其新值。`ignore` 和 `nullIfEmpty` 都使用 Go 字段名。

默认保留新值。指定 `nullIfEmpty` 后，只有列出的字段变为空字符串时才写入 `nil`。原本就为空的字段不会产生变更，普通文本、`false` 和数字零仍按原值返回。

## 示例

```go
import (
    "fmt"
    "github.com/fireflycore/go-utils/structx"
)

type User struct {
    Name string
    Age  int
}

func main() {
    // StructConvert
    u1 := User{Name: "Alice", Age: 30}
    var u2 User
    if err := structx.StructConvert(&u1, &u2); err != nil {
        panic(err)
    }
    
    // DiffStruct
    oldUser := User{Name: "Bob", Age: 20}
    newUser := User{Name: "Bob", Age: 21}
    diff := structx.DiffStruct(oldUser, newUser, nil)
    fmt.Println(diff) // map[Age:21]

    type API struct{ GroupId, Description string }
    oldAPI := API{GroupId: "group-1", Description: "demo"}
    changes := structx.DiffStruct(oldAPI, API{}, nil, "GroupId")
    fmt.Printf("%#v %q\n", changes["GroupId"], changes["Description"]) // <nil> ""
}
```
