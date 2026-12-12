package null

import (
	"encoding/json"
	"testing"
	"time"
)

// TestDateTimeFormat 校验 DateTime 按 SQL 格式序列化，并能在本地时区原样解析回来。
// 这是行情落库的关键约定：JSON 里的时间字符串必须和数据库列格式一致。
func TestDateTimeFormat(t *testing.T) {
	loc := time.Local
	want := time.Date(2026, 12, 12, 9, 30, 5, 0, loc)

	var dt DateTime
	if err := json.Unmarshal([]byte(`"2026-12-12 09:30:05"`), &dt); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if !dt.IsValid() || !dt.DateTime.Equal(want) {
		t.Fatalf("解析结果 = %v, want %v", dt.DateTime, want)
	}

	b, err := json.Marshal(dt)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(b) != `"2026-12-12 09:30:05"` {
		t.Fatalf("序列化 = %s", b)
	}

	// 空对象同样视为未赋值（部分前端会传 {}）
	var emptied DateTime
	if err := json.Unmarshal([]byte(`{}`), &emptied); err != nil {
		t.Fatalf("UnmarshalJSON({}): %v", err)
	}
	if emptied.IsValid() {
		t.Fatalf("{} 应解析为空值")
	}

	// 非法格式必须报错，不能静默变成零值时间
	var bad DateTime
	if err := json.Unmarshal([]byte(`"2026/12/12"`), &bad); err == nil {
		t.Fatalf("非法格式应报错")
	}
}

// TestTimeTypeDelegatesToStdlib 校验 Time 类型沿用标准库 RFC3339 语义。
func TestTimeTypeDelegatesToStdlib(t *testing.T) {
	var tm Time
	if err := json.Unmarshal([]byte(`"2026-12-12T09:30:05+08:00"`), &tm); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if !tm.IsValid() || tm.Time.Hour() != 9 {
		t.Fatalf("解析结果 = %v", tm.Time)
	}
	if b, _ := json.Marshal(tm); string(b) != `"2026-12-12T09:30:05+08:00"` {
		t.Fatalf("序列化 = %s", b)
	}
}

// TestTimeLikeScan 校验时间类类型从驱动取值扫描的规则：
// 只接受 time.Time，字符串一律报错（避免隐式格式猜测导致的时区错误）。
func TestTimeLikeScan(t *testing.T) {
	now := time.Date(2026, 12, 12, 9, 30, 5, 0, time.Local)

	var dt DateTime
	if err := dt.Scan(now); err != nil {
		t.Fatalf("Scan(time.Time): %v", err)
	}
	if !dt.IsValid() || !dt.DateTime.Equal(now) {
		t.Fatalf("扫描结果 = %v", dt.DateTime)
	}
	if v, _ := dt.Value(); v == nil {
		t.Fatalf("有效值落库不应为 NULL")
	}

	var bad DateTime
	if err := bad.Scan("2026-12-12 09:30:05"); err == nil {
		t.Fatalf("Scan(string) 应报错")
	}
	if err := bad.Scan(nil); err != nil || bad.IsSet() {
		t.Fatalf("Scan(nil) 应清空: err=%v %+v", err, bad)
	}

	// Date / CTime / TimeStamp 各自只保留对应精度
	var d Date
	if err := d.UnmarshalJSON([]byte(`"2026-12-12"`)); err != nil {
		t.Fatalf("Date 解析: %v", err)
	}
	if b, _ := d.MarshalJSON(); string(b) != `"2026-12-12"` {
		t.Fatalf("Date 序列化 = %s", b)
	}

	var c CTime
	if err := c.UnmarshalJSON([]byte(`"09:30:05"`)); err != nil {
		t.Fatalf("CTime 解析: %v", err)
	}
	if b, _ := c.MarshalJSON(); string(b) != `"09:30:05"` {
		t.Fatalf("CTime 序列化 = %s", b)
	}

	var ts TimeStamp
	if err := ts.Scan(now); err != nil {
		t.Fatalf("TimeStamp 扫描: %v", err)
	}
	if b, _ := ts.MarshalJSON(); string(b) != `"2026-12-12 09:30:05.000000"` {
		t.Fatalf("TimeStamp 序列化 = %s", b)
	}
}
