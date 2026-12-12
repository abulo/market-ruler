package null

import (
	"database/sql/driver"
	"encoding/json"
	"testing"
)

// TestStringLifecycle 覆盖 String 的构建、有效性判定、JSON / 文本编解码与 SQL 读写。
func TestStringLifecycle(t *testing.T) {
	var zero String
	if zero.IsValid() || zero.IsSet() {
		t.Fatalf("零值应为未赋值：IsValid=%v IsSet=%v", zero.IsValid(), zero.IsSet())
	}
	if b, _ := zero.MarshalJSON(); string(b) != "null" {
		t.Fatalf("零值 MarshalJSON = %s, want null", b)
	}
	if v, _ := zero.Value(); v != nil {
		t.Fatalf("零值 Value = %v, want nil（落库为 NULL）", v)
	}
	if zero.Ptr() != nil {
		t.Fatalf("零值 Ptr 应为 nil")
	}
	if zero.Result() != "NULL" || zero.ValueOrDefault() != "" {
		t.Fatalf("零值 Result/ValueOrDefault 不符：%q %q", zero.Result(), zero.ValueOrDefault())
	}

	// 显式赋值为 null：Set=true、Valid=false —— 用来区分"字段没出现"和"字段是 null"
	var fromNull String
	if err := json.Unmarshal([]byte("null"), &fromNull); err != nil {
		t.Fatalf("反序列化 null 失败: %v", err)
	}
	if !fromNull.IsSet() || fromNull.IsValid() {
		t.Fatalf("null 应为已赋值但无效：IsSet=%v IsValid=%v", fromNull.IsSet(), fromNull.IsValid())
	}
	if b, _ := json.Marshal(fromNull); string(b) != "null" {
		t.Fatalf("null 回写 = %s, want null", b)
	}

	// 有效值往返
	var v String
	if err := json.Unmarshal([]byte(`"贵州茅台"`), &v); err != nil {
		t.Fatalf("反序列化有效值失败: %v", err)
	}
	if !v.IsValid() || v.ValueOrDefault() != "贵州茅台" {
		t.Fatalf("有效值解析错误: %+v", v)
	}
	if b, _ := json.Marshal(v); string(b) != `"贵州茅台"` {
		t.Fatalf("有效值回写 = %s", b)
	}
	if p := v.Ptr(); p == nil || *p != "贵州茅台" {
		t.Fatalf("Ptr 应指向内部取值")
	}

	// 文本编解码：空文本 = 空值
	var txt String
	if err := txt.UnmarshalText(nil); err != nil || txt.IsValid() {
		t.Fatalf("空文本应为空值: err=%v valid=%v", err, txt.IsValid())
	}
	if err := txt.UnmarshalText([]byte("600519")); err != nil || txt.ValueOrDefault() != "600519" {
		t.Fatalf("文本写入失败: err=%v value=%q", err, txt.ValueOrDefault())
	}

	// 构造器语义
	if s := StringFromPtr(nil); s.IsValid() || !s.IsSet() {
		t.Fatalf("StringFromPtr(nil) 应为已赋值空值")
	}
	if s := StringFrom("x"); !s.IsValid() {
		t.Fatalf("StringFrom 应有效")
	}

	// SQL 扫描：nil 清空，字符串写入
	var scanned String
	if err := scanned.Scan(nil); err != nil || scanned.IsValid() || scanned.IsSet() {
		t.Fatalf("Scan(nil) 应清空状态: err=%v %+v", err, scanned)
	}
	if err := scanned.Scan([]byte("000001")); err != nil || scanned.ValueOrDefault() != "000001" {
		t.Fatalf("Scan([]byte) 失败: err=%v %q", err, scanned.ValueOrDefault())
	}
	if v, _ := scanned.Value(); v != driver.Value("000001") {
		t.Fatalf("Value = %v", v)
	}

	// SetValid 一次性置值
	var setValid String
	setValid.SetValid("平安银行")
	if !setValid.IsValid() || setValid.ValueOrDefault() != "平安银行" {
		t.Fatalf("SetValid 失败: %+v", setValid)
	}
}

// TestStringJSONRoundTripInStruct 校验 omitempty / null 在真实结构体里的行为差异。
func TestStringJSONRoundTripInStruct(t *testing.T) {
	type row struct {
		Present *String `json:"present,omitempty"`
		Null    *String `json:"null,omitempty"`
		Value   *String `json:"value,omitempty"`
	}

	cases := []struct {
		name string
		in   string
	}{
		{"缺省字段", `{}`},
		{"显式 null", `{"null":null}`},
		{"有效值", `{"value":"abc"}`},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var r row
			if err := json.Unmarshal([]byte(c.in), &r); err != nil {
				t.Fatalf("反序列化: %v", err)
			}
			out, err := json.Marshal(r)
			if err != nil {
				t.Fatalf("序列化: %v", err)
			}
			// 空值不落库、不回显，显式 null 与缺省字段序列化结果相同，这是业务约定
			if c.in == `{}` && string(out) != `{}` {
				t.Fatalf("缺省字段回写 = %s, want {}", out)
			}
			if c.in == `{"value":"abc"}` && string(out) != `{"value":"abc"}` {
				t.Fatalf("有效值回写 = %s", out)
			}
		})
	}
}
