package area

import (
	"errors"
	"regexp"
	"strings"
)

// 省级映射
var provinceMap = map[string]string{
	"北京市":      "北京",
	"天津市":      "天津",
	"上海市":      "上海",
	"重庆市":      "重庆",
	"河北省":      "河北",
	"山西省":      "山西",
	"内蒙古自治区":   "内蒙古",
	"辽宁省":      "辽宁",
	"吉林省":      "吉林",
	"黑龙江省":     "黑龙江",
	"江苏省":      "江苏",
	"浙江省":      "浙江",
	"安徽省":      "安徽",
	"福建省":      "福建",
	"江西省":      "江西",
	"山东省":      "山东",
	"河南省":      "河南",
	"湖北省":      "湖北",
	"湖南省":      "湖南",
	"广东省":      "广东",
	"广西壮族自治区":  "广西",
	"海南省":      "海南",
	"四川省":      "四川",
	"贵州省":      "贵州",
	"云南省":      "云南",
	"西藏自治区":    "西藏",
	"陕西省":      "陕西",
	"甘肃省":      "甘肃",
	"青海省":      "青海",
	"宁夏回族自治区":  "宁夏",
	"新疆维吾尔自治区": "新疆",
	"香港特别行政区":  "香港",
	"澳门特别行政区":  "澳门",
}

// 单级行政区
var singleLevel = map[string]bool{
	"北京市":     true,
	"天津市":     true,
	"上海市":     true,
	"重庆市":     true,
	"香港特别行政区": true,
	"澳门特别行政区": true,
}

// 56个民族全称
var ethnicWords = []string{
	"汉族", "蒙古族", "回族", "藏族", "维吾尔族", "苗族", "彝族", "壮族",
	"布依族", "朝鲜族", "满族", "侗族", "瑶族", "白族", "土家族", "哈尼族",
	"哈萨克族", "傣族", "黎族", "傈僳族", "佤族", "畲族", "高山族", "拉祜族",
	"水族", "东乡族", "纳西族", "景颇族", "柯尔克孜族", "土族", "达斡尔族",
	"仫佬族", "羌族", "布朗族", "撒拉族", "毛南族", "仡佬族", "锡伯族",
	"阿昌族", "普米族", "塔吉克族", "怒族", "乌孜别克族", "俄罗斯族",
	"鄂温克族", "德昂族", "保安族", "裕固族", "京族", "塔塔尔族", "独龙族",
	"鄂伦春族", "赫哲族", "门巴族", "珞巴族", "基诺族",
	"哈萨克", "蒙古", "维吾尔", // 简称也要清（关键修复）
	"布依", "朝鲜", "土家", "哈尼",
	"傈僳", "高山", "拉祜",
	"东乡", "纳西", "景颇", "柯尔克孜", "达斡尔",
	"仫佬", "羌", "布朗", "撒拉", "毛南", "仡佬", "锡伯",
	"阿昌", "普米", "塔吉克", "乌孜别克", "俄罗斯",
	"鄂温克", "德昂", "保安", "裕固", "塔塔尔", "独龙",
	"鄂伦春", "赫哲", "门巴", "珞巴", "基诺",
}

// 行政后缀
var areaSuffix = []string{
	"自治州", "地区", "盟", "市", "区", "县", "自治县", "旗", "自治旗",
}

// GetProvinceCity 最终稳定版
func GetProvinceCity(addr string) (province, city string, err error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", "", errors.New("地址为空")
	}

	provinceList := make([]string, 0)

	for k := range provinceMap {
		provinceList = append(provinceList, k)
	}

	// 匹配省级
	var fullProv string
	for _, p := range provinceList {
		if strings.Contains(addr, p) {
			fullProv = p
			break
		}
	}
	if fullProv == "" {
		return "", "", errors.New("未识别省级")
	}
	province = provinceMap[fullProv]

	// 直辖市/港澳
	if singleLevel[fullProv] {
		return province, province, nil
	}

	// 截取省级后面内容
	after := addr[strings.Index(addr, fullProv)+len(fullProv):]

	// 匹配 市/自治州/地区/盟（只取第一个）
	re := regexp.MustCompile(`^[\p{Han}]+?(市|自治州|地区|盟)`)
	cityRaw := re.FindString(after)
	if cityRaw == "" {
		return province, "", errors.New("未识别市级")
	}

	// 清洗：先删民族，再删后缀
	city = cleanCityName(cityRaw)
	return province, city, nil
}

// 核心清洗函数（真正解决问题）
func cleanCityName(name string) string {
	res := name

	// 1. 先删除所有民族名称（关键！）
	for _, eth := range ethnicWords {
		res = strings.ReplaceAll(res, eth, "")
	}

	// 2. 再删除行政后缀
	for _, suf := range areaSuffix {
		res = strings.TrimSuffix(res, suf)
	}

	return strings.TrimSpace(res)
}
