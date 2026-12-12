package null

import (
	"encoding/json"
	"testing"
)

// TestJSONThreeStates 覆盖 JSON 列最容易踩的三态语义：
// 字段未出现（Set=false）、字段为 null（Set=true/Valid=false）、字段有内容（Set/Valid=true）。
func TestJSONThreeStates(t *testing.T) {
	var zero JSON
	if zero.IsSet() || zero.IsValid() {
		t.Fatalf("零值应为未赋值")
	}
	if b, _ := zero.MarshalJSON(); string(b) != "null" {
		t.Fatalf("零值序列化 = %s, want null", b)
	}

	var nulled JSON
	if err := json.Unmarshal([]byte("null"), &nulled); err != nil {
		t.Fatalf("UnmarshalJSON(null): %v", err)
	}
	if !nulled.IsSet() || nulled.IsValid() {
		t.Fatalf("null 应为已赋值无效：Set=%v Valid=%v", nulled.IsSet(), nulled.IsValid())
	}
	if v, _ := nulled.Value(); v != nil {
		t.Fatalf("null 落库应为 NULL，实际 %v", v)
	}

	var filled JSON
	if err := json.Unmarshal([]byte(`{"a":1,"b":"x"}`), &filled); err != nil {
		t.Fatalf("UnmarshalJSON(对象): %v", err)
	}
	if !filled.IsValid() || string(filled.JSON) != `{"a":1,"b":"x"}` {
		t.Fatalf("内容解析错误: %+v", filled)
	}
	// 原样回写，不重新编码（避免键顺序与空格被改写）
	if b, _ := filled.MarshalJSON(); string(b) != `{"a":1,"b":"x"}` {
		t.Fatalf("回写 = %s", b)
	}

	// 解构到目标对象
	var dest struct {
		A int
		B string
	}
	if err := filled.Unmarshal(&dest); err != nil {
		t.Fatalf("Unmarshal(dest): %v", err)
	}
	if dest.A != 1 || dest.B != "x" {
		t.Fatalf("解构结果 = %+v", dest)
	}
	if err := filled.Unmarshal(nil); err == nil {
		t.Fatalf("传给 nil 目标应报错")
	}
}

// TestJSONMarshalHelper 校验 Marshal(obj) 与 JSON null 的转换规则。
func TestJSONMarshalHelper(t *testing.T) {
	var j JSON
	if err := j.Marshal(map[string]int{"k": 1}); err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if !j.IsValid() || string(j.JSON) != `{"k":1}` {
		t.Fatalf("Marshal 结果 = %+v", j)
	}
	// 编码结果为 JSON null 时视为空值，落库为 SQL NULL
	var nilJSON JSON
	if err := nilJSON.Marshal(nil); err != nil {
		t.Fatalf("Marshal(nil): %v", err)
	}
	if nilJSON.IsValid() {
		t.Fatalf("Marshal(nil) 应得到空值")
	}
}

// TestJSONFrom 校验构造器对 nil 与空切片的区分。
func TestJSONFrom(t *testing.T) {
	if j := JSONFrom(nil); j.IsValid() {
		t.Fatalf("JSONFrom(nil) 应为空值")
	}
	if j := JSONFrom([]byte{}); !j.IsValid() {
		t.Fatalf("JSONFrom(空切片) 仍应视为有效")
	}
	if j := JSONFromPtr(nil); j.IsValid() || !j.IsSet() {
		t.Fatalf("JSONFromPtr(nil) 应为已赋值空值")
	}
}

// TestJSONTextAndScan 校验文本编解码与 SQL 扫描。
func TestJSONTextAndScan(t *testing.T) {
	var j JSON
	if err := j.UnmarshalText(nil); err != nil || j.IsValid() {
		t.Fatalf("空文本应为空值: err=%v valid=%v", err, j.IsValid())
	}
	if err := j.UnmarshalText([]byte(`[1,2]`)); err != nil || string(j.JSON) != `[1,2]` {
		t.Fatalf("文本写入失败: err=%v json=%s", err, j.JSON)
	}

	var scanned JSON
	if err := scanned.Scan(nil); err != nil || scanned.IsSet() {
		t.Fatalf("Scan(nil) 应清空: err=%v %+v", err, scanned)
	}
	if err := scanned.Scan([]byte(`{"x":true}`)); err != nil || !scanned.IsValid() {
		t.Fatalf("Scan([]byte) 失败: err=%v %+v", err, scanned)
	}
	if scanned.Result() != `{"x":true}` {
		t.Fatalf("Result = %s", scanned.Result())
	}
}
