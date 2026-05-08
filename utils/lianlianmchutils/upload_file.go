package lianlianmchutils

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	//"image"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type UploadImageRequest struct {
	// 内容类型,UBO_IMAGE 受益所有人文件;USER_IMAGE 用户相关影印文件;JIEHUIBAO_MATERIALS 结汇宝证明材料;SUPPLEMENT_CSV
	// 补单对账CSV文件
	ContextType string `json:"context_type"`
	// Base64转码
	FileContext string `json:"file_context"`
	// png,jpg,pdf,doc,docx,zip(不区分大小写)
	FileType string `json:"file_type"`
	// 请求时间戳
	Timestamp string `json:"timestamp"`
	// 进件请求流水号
	TxnSeqno string `json:"txn_seqno"`
	// 交易时间,商户系统交易时间,格式：yyyyMMddHHmmss
	TxnTime string `json:"txn_time"`
	// 商户号,ACCP系统分配给平台商户的唯一编号
	UserNo string `json:"user_no"`
}

type UploadImageResponse struct {
	// 文件编号, 成功时返回
	DocID *string `json:"doc_id,omitempty"`
	// 交易结果代码
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 商户流水号
	TxnSeqno string `json:"txn_seqno"`
}

// 上传图片
func UploadImage(env, platformId, mchId, SpNo, userId, txnSeqno, imagePath string) (string, error) {
	url := GetFileUrl(env, "")
	if env == LianEnvTest {
		url += "/merchant/v1/file/uploadfile"
	} else if env == LianEnvProduction {
		url += "/v1/file/uploadfile"
	}
	file, err := os.Open(imagePath)
	if err != nil {
		fmt.Println("打开文件失败:", err)
		return "", fmt.Errorf("打开文件失败: %v", err.Error())
	}
	defer file.Close()
	// 读取网络图片内容到字节切片
	//_, format, err := image.Decode(file)
	//if err != nil {
	//	fmt.Println("解码图片失败:", err)
	//	return "", fmt.Errorf("解码图片失败: %v", err.Error())
	//}
	//fmt.Println("图片格式:", format)
	// 将文件指针重置到文件开头（因为 Decode 已经读取了文件）
	//file.Seek(0, 0)
	// 根据文件扩展名确定文件类型
	format := strings.ToLower(filepath.Ext(imagePath))
	format = strings.TrimPrefix(format, ".") // 去掉前缀 "."
	fmt.Println("文件格式:", format)

	fileInfo, _ := file.Stat()
	fileSize := fileInfo.Size()
	buffer := make([]byte, fileSize)
	file.Read(buffer)
	// 将文件内容进行Base64编码（去掉前缀）
	base64Data := base64.StdEncoding.EncodeToString(buffer)
	base64Data = strings.TrimPrefix(base64Data, "data:image/png;base64,")

	// 构建请求数据
	data := UploadImageRequest{
		ContextType: ContextTypeUserImage,
		FileContext: base64Data,
		FileType:    format,
		Timestamp:   utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		TxnSeqno:    txnSeqno,
		TxnTime:     utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		UserNo:      userId,
	}
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, SpNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return "", fmt.Errorf("发送请求出错: %v", err)
	}

	// 解析响应数据获取doc_id
	// 输出响应内容
	red := UploadImageResponse{}
	err = json.Unmarshal(responseData, &red)
	if err != nil {
		return "", fmt.Errorf("上传图片反序列失败: %v", err.Error())
	}
	fmt.Println("上传返回：", red)
	if red.RetCode != LianRedOk {
		return "", fmt.Errorf("上传图片失败: %v", red.RetMsg)
	}
	return *red.DocID, nil
}
