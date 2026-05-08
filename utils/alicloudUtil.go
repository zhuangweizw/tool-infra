package utils

import (
	"encoding/json"
	"fmt"
)

//获取物流信息
func GetExpressInfo(no string, ktype string, appCode string) (interface{}, error) {
	var url = fmt.Sprintf("https://wuliu.market.alicloudapi.com/kdi?no=%v&type=%v", no, ktype)
	var res = make(map[string]interface{})

	header := make(map[string]string)
	header["Authorization"] = fmt.Sprint("APPCODE ", appCode)
	resByte, err := GetHeader(url, header)
	if err != nil {
		return nil, err
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return nil, err
	}

	if res["status"].(string) != "0" {
		err = fmt.Errorf(res["msg"].(string))
		return nil, err
	}
	return res["result"], nil
}
