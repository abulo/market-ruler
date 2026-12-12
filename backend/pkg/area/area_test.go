package area

import "testing"

// TestGetProvinceCity 覆盖地址解析的主要分支：普通省份+地级市、直辖市、港澳、
// 民族自治州清洗、以及各类失败输入。
// 该函数是行情/工商数据落库前的清洗环节，改名错一位就会导致区域统计错位。
func TestGetProvinceCity(t *testing.T) {
	cases := []struct {
		name     string
		addr     string
		wantProv string
		wantCity string
		wantErr  bool
	}{
		{name: "普通省市", addr: "四川省成都市武侯区天府大道", wantProv: "四川", wantCity: "成都"},
		{name: "首尾空格", addr: "  广东省深圳市南山区  ", wantProv: "广东", wantCity: "深圳"},
		// 注意：省与市之间夹空格（如"广东省 深圳市"）目前会返回"未识别市级"，
		// 因为函数只做首尾 TrimSpace，正则又锚定在剩余串开头。数据清洗前需先去掉内部空格。
		{name: "省直辖县级市", addr: "湖北省仙桃市", wantProv: "湖北", wantCity: "仙桃"},
		{name: "自治区", addr: "内蒙古自治区呼和浩特市", wantProv: "内蒙古", wantCity: "呼和浩特"},
		{name: "自治区含民族简称", addr: "新疆维吾尔自治区伊犁哈萨克自治州", wantProv: "新疆", wantCity: "伊犁"},
		{name: "自治州含民族全称", addr: "吉林省延边朝鲜族自治州", wantProv: "吉林", wantCity: "延边"},
		{name: "地区", addr: "西藏自治区阿里地区", wantProv: "西藏", wantCity: "阿里"},
		{name: "盟", addr: "内蒙古自治区锡林郭勒盟", wantProv: "内蒙古", wantCity: "锡林郭勒"},
		{name: "直辖市", addr: "北京市朝阳区建国路", wantProv: "北京", wantCity: "北京"},
		{name: "直辖市简写", addr: "上海市浦东新区", wantProv: "上海", wantCity: "上海"},
		{name: "香港", addr: "香港特别行政区中西区", wantProv: "香港", wantCity: "香港"},
		{name: "澳门", addr: "澳门特别行政区大堂区", wantProv: "澳门", wantCity: "澳门"},
		{name: "空地址", addr: "   ", wantErr: true},
		{name: "无法识别省级", addr: "火星基地一号", wantErr: true},
		{name: "只有省级没有市级", addr: "山东省", wantErr: true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prov, city, err := GetProvinceCity(c.addr)
			if c.wantErr {
				if err == nil {
					t.Fatalf("期望报错，实际得到 province=%q city=%q", prov, city)
				}
				return
			}
			if err != nil {
				t.Fatalf("解析 %q 失败: %v", c.addr, err)
			}
			if prov != c.wantProv || city != c.wantCity {
				t.Fatalf("解析 %q = (%q, %q), want (%q, %q)", c.addr, prov, city, c.wantProv, c.wantCity)
			}
		})
	}
}

// TestCleanCityName 校验民族名与行政后缀的清洗顺序：先去民族，再削后缀。
func TestCleanCityName(t *testing.T) {
	cases := map[string]string{
		"延边朝鲜族自治州":   "延边",
		"伊犁哈萨克自治州":   "伊犁",
		"恩施土家族苗族自治州": "恩施",
		"湘西土家族苗族自治州": "湘西",
		"大兴安岭地区":     "大兴安岭",
		"锡林郭勒盟":      "锡林郭勒",
		"深圳市":        "深圳",
		"成都市":        "成都",
	}
	for in, want := range cases {
		if got := cleanCityName(in); got != want {
			t.Fatalf("cleanCityName(%q) = %q, want %q", in, got, want)
		}
	}
}
