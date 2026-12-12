package null

import (
	"database/sql/driver"
	"encoding/json"
	"reflect"
	"testing"
)

// nullableValue 归纳本包可空标量类型的公共能力，供泛型用例统一校验。
type nullableValue interface {
	json.Marshaler
	json.Unmarshaler
	IsValid() bool
	IsSet() bool
	Value() (driver.Value, error)
}

// runNullableSuite 用同一套断言校验"零值 / null / 有效值 / SQL 扫描"四种状态。
// 本包全部标量类型的 API 形态一致，用泛型避免十几次复制粘贴。
func runNullableSuite[T any, PT interface {
	*T
	nullableValue
	Scan(any) error
}](t *testing.T, validJSON string, driverValue any) {
	t.Helper()

	t.Run("零值为空值", func(t *testing.T) {
		v := PT(new(T))
		if v.IsValid() || v.IsSet() {
			t.Fatalf("零值应为未赋值：IsValid=%v IsSet=%v", v.IsValid(), v.IsSet())
		}
		b, err := v.MarshalJSON()
		if err != nil {
			t.Fatalf("MarshalJSON: %v", err)
		}
		if string(b) != "null" {
			t.Fatalf("零值序列化 = %s, want null", b)
		}
		if got, _ := v.Value(); got != nil {
			t.Fatalf("零值 Value = %v, want nil", got)
		}
	})

	t.Run("显式 null", func(t *testing.T) {
		v := PT(new(T))
		if err := v.UnmarshalJSON([]byte("null")); err != nil {
			t.Fatalf("UnmarshalJSON(null): %v", err)
		}
		if !v.IsSet() || v.IsValid() {
			t.Fatalf("null 应为已赋值但无效：IsSet=%v IsValid=%v", v.IsSet(), v.IsValid())
		}
		if b, _ := v.MarshalJSON(); string(b) != "null" {
			t.Fatalf("null 回写 = %s", b)
		}
	})

	t.Run("有效值往返", func(t *testing.T) {
		v := PT(new(T))
		if err := v.UnmarshalJSON([]byte(validJSON)); err != nil {
			t.Fatalf("UnmarshalJSON(%s): %v", validJSON, err)
		}
		if !v.IsValid() {
			t.Fatalf("解析 %s 后应有效", validJSON)
		}
		b, err := v.MarshalJSON()
		if err != nil {
			t.Fatalf("MarshalJSON: %v", err)
		}
		if string(b) != validJSON {
			t.Fatalf("回写 = %s, want %s", b, validJSON)
		}
		got, err := v.Value()
		if err != nil {
			t.Fatalf("Value: %v", err)
		}
		if !sameDriverValue(got, driverValue) {
			t.Fatalf("Value = %#v, want %#v", got, driverValue)
		}
	})

	t.Run("SQL 扫描", func(t *testing.T) {
		v := PT(new(T))
		if err := v.Scan(nil); err != nil || v.IsValid() || v.IsSet() {
			t.Fatalf("Scan(nil) 应清空: err=%v %+v", err, v)
		}
		if err := v.Scan(driverValue); err != nil {
			t.Fatalf("Scan(%#v): %v", driverValue, err)
		}
		if !v.IsValid() {
			t.Fatalf("Scan(%#v) 后应有效", driverValue)
		}
		got, _ := v.Value()
		if !sameDriverValue(got, driverValue) {
			t.Fatalf("扫描后 Value = %#v, want %#v", got, driverValue)
		}
	})
}

// sameDriverValue 断言落库取值等值。
// 本包把窄整数（Int8/16/32、Uint8/16/32）统一归一成 int64 交给驱动，
// 因此不能直接 reflect.DeepEqual 比较原始类型，需要按数值语义比对。
func sameDriverValue(got, want any) bool {
	if reflect.DeepEqual(got, want) {
		return true
	}
	gv, wv := reflect.ValueOf(got), reflect.ValueOf(want)
	if !gv.IsValid() || !wv.IsValid() {
		return false
	}
	if gv.Kind() == reflect.Int64 {
		switch wv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return gv.Int() == wv.Int()
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return gv.Int() == int64(wv.Uint())
		}
	}
	if gv.Kind() == reflect.Float64 && (wv.Kind() == reflect.Float32 || wv.Kind() == reflect.Float64) {
		return gv.Float() == wv.Float()
	}
	return false
}

// TestNullablePrimitives 覆盖业务里最常用的整数 / 浮点 / 布尔可空类型。
func TestNullablePrimitives(t *testing.T) {
	runNullableSuite[Int64, *Int64](t, "42", int64(42))
	runNullableSuite[Int8, *Int8](t, "42", int8(42))
	runNullableSuite[Int16, *Int16](t, "42", int16(42))
	runNullableSuite[Int32, *Int32](t, "42", int32(42))
	runNullableSuite[Int, *Int](t, "42", 42)
	runNullableSuite[Uint8, *Uint8](t, "42", uint8(42))
	runNullableSuite[Uint16, *Uint16](t, "42", uint16(42))
	runNullableSuite[Uint32, *Uint32](t, "42", uint32(42))
	runNullableSuite[Uint, *Uint](t, "42", uint(42))
	runNullableSuite[Uint64, *Uint64](t, "42", uint64(42))
	runNullableSuite[Float32, *Float32](t, "3.25", float32(3.25))
	runNullableSuite[Float64, *Float64](t, "3.25", 3.25)
	runNullableSuite[Bool, *Bool](t, "true", true)
}

// TestNullableJSONInvalid 校验非法 JSON 必须报错，而不是静默吞掉。
func TestNullableJSONInvalid(t *testing.T) {
	var i Int64
	if err := i.UnmarshalJSON([]byte(`"abc"`)); err == nil {
		t.Fatalf("Int64 解析非数字应报错")
	}
	var b Bool
	if err := json.Unmarshal([]byte(`"not-bool"`), &b); err == nil {
		t.Fatalf("Bool 解析非布尔应报错")
	}
}
