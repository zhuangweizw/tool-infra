package utils

import (
	"encoding/json"
	"fmt"
)

var restHost = "rest-hangzhou.goeasy.io"

//发送消息
func SendGoeasyMsg(appkey string, channel string, content string) (err error) {
	var sendMsgUrl = fmt.Sprintf("https://%v/publish", restHost)
	var res = make(map[string]interface{})

	data := make(map[string]interface{})
	data["appkey"] = appkey
	data["channel"] = channel
	data["content"] = content
	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(sendMsgUrl, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res["code"].(float64) != 200 {
		err = fmt.Errorf(res["content"].(string))
		return
	}
	return
}

//检测客户端在线状态
func CheckClientStatus(appkey string, channels []string) (res map[string]interface{}, err error) {
	var channelVar string
	for index, channel := range channels {
		var andSymbols = ""
		for i := 0; i <= index; i++ {
			andSymbols += "&"
		}
		channelVar += fmt.Sprint(andSymbols, "channel=", channel)

	}
	var url = fmt.Sprintf("https://%v/herenow?appkey=%v%v&includeUsers=true", restHost, appkey, channelVar)
	// res = make(map[string]interface{})

	resByte, err1 := Get(url)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res["code"].(float64) != 200 {
		err = fmt.Errorf(res["content"].(string))
		return
	}
	return
}
