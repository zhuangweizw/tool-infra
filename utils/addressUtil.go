package utils

import (
	"regexp"
	"strings"
)

type Address struct {
	Province string
	City     string
	District string
	Detail   string
}

// 地址解析主函数
func ParseAddress(address string) Address {
	cleaned := strings.TrimSpace(address)
	province, cleaned := extractProvince(cleaned)
	city, district, detail := parseCityDistrict(province, cleaned)

	return Address{
		Province: province,
		City:     city,
		District: district,
		Detail:   strings.TrimSpace(detail),
	}
}

// 省份提取（包含4个直辖市）
func extractProvince(address string) (string, string) {
	// 按匹配优先级排序（特殊行政区在前）
	provinces := []string{
		"内蒙古自治区", "广西壮族自治区", "西藏自治区", "宁夏回族自治区",
		"新疆维吾尔自治区", "香港特别行政区", "澳门特别行政区",
		"北京市", "上海市", "天津市", "重庆市",
		"河北省", "山西省", "辽宁省", "吉林省", "黑龙江省", "江苏省",
		"浙江省", "安徽省", "福建省", "江西省", "山东省", "河南省",
		"湖北省", "湖南省", "广东省", "海南省", "四川省", "贵州省",
		"云南省", "陕西省", "甘肃省", "青海省", "台湾省",
	}

	for _, p := range provinces {
		if strings.HasPrefix(address, p) {
			return p, address[len(p):]
		}
	}
	return "", address
}

// 市、区解析逻辑
func parseCityDistrict(province, address string) (string, string, string) {
	// 处理直辖市（市与省同名）
	if isMunicipality(province) {
		district, detail := extractDistrict(address)
		return province, district, detail
	}

	// 处理常规省份（先提取市再提取区）
	city, remaining := extractCity(address)
	district, detail := extractDistrict(remaining)
	return city, district, detail
}

// 直辖市判断
func isMunicipality(province string) bool {
	municipalities := map[string]bool{
		"北京市": true, "上海市": true, "天津市": true, "重庆市": true,
	}
	return municipalities[province]
}

// 城市提取（支持副省级城市）
func extractCity(address string) (string, string) {
	// 城市后缀匹配（包含计划单列市）
	re := regexp.MustCompile(`^(\S+?[市|自治州])`)
	match := re.FindStringSubmatch(address)
	if len(match) > 0 {
		return match[1], address[len(match[1]):]
	}
	return "", address
}

// 区级提取（支持各种区划类型）
func extractDistrict(address string) (string, string) {
	// 匹配区级行政区划（包含开发区等特殊区划）
	re := regexp.MustCompile(`^(\S+?[区|县|市|旗|自治县|盟|岛])`)
	match := re.FindStringSubmatch(address)
	if len(match) > 0 {
		return match[1], address[len(match[1]):]
	}
	return "", address
}
