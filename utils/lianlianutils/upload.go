package lianlianutils

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"image"
	"os"
	"strings"
	"time"
)

// 请求上传图片文件的结构体定义
type ReqUploadImage struct {
	Timestamp   string `json:"timestamp"`    // 时间戳，格式为 YYYYMMDDHHMMSS
	OidPartner  string `json:"oid_partner"`  // 合作方订单号
	UserID      string `json:"user_id"`      // 用户ID
	TxnSeqno    string `json:"txn_seqno"`    // 交易流水号，使用 Sony ID 生成
	TxnTime     string `json:"txn_time"`     // 交易时间，格式为 YYYYMMDDHHMMSS
	FileType    string `json:"file_type"`    // 文件类型，例如 "png"
	ContextType string `json:"context_type"` // 上下文类型，例如 "USER_IMAGE"
	FileContext string `json:"file_context"` // 文件内容，Base64 编码
}

// 响应上传图片文件的结构体定义
type RedUploadImage struct {
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	OidPartner string `json:"oid_partner"`
	TxnSeqno   string `json:"txn_seqno"`
	DocID      string `json:"doc_id"`
}

// UploadImage 函数用于上传图片文件到指定环境的服务器。
//
// 参数：
//
//	env: 字符串类型，表示上传图片文件的目标环境。
//	oidPartner: 字符串类型，合作商ID。
//	userId: 字符串类型，用户ID。
//	imageUrl: 字符串类型，要上传的图片文件的URL地址。
//
// 返回值：
//
//	如果上传成功，返回包含文档ID的字符串和一个nil错误。
//	如果上传失败，返回一个空字符串和一个包含错误信息的error对象。
//
// 说明：
//  1. 根据环境参数和上传路径获取上传图片的API URL。
//  2. 使用HTTP GET请求获取图片文件内容。
//  3. 读取图片内容到字节切片中，并进行Base64编码（去除前缀）。
//  4. 构建包含图片文件信息的请求数据结构体ReqUploadImage。
//  5. 将请求数据序列化为JSON格式，并设置请求头。
//  6. 发送POST请求到指定的URL，并接收响应数据。
//  7. 解析响应数据到结构体RedUploadImage中，以获取文档ID和其他响应信息。
//  8. 如果响应的RetCode不等于LianRedOk，则返回错误信息；否则，返回文档ID。
func UploadImage(env, oidPartner, userId, imagePath string) (string, error) {
	url := GetFileUrl(env, "v1/documents/upload")
	file, err := os.Open(imagePath)
	if err != nil {
		fmt.Println("打开文件失败:", err)
		return "", fmt.Errorf("打开文件失败: %v", err.Error())
	}
	defer file.Close()
	// 读取网络图片内容到字节切片
	_, format, err := image.Decode(file)
	if err != nil {
		fmt.Println("解码图片失败:", err)
		return "", fmt.Errorf("解码图片失败: %v", err.Error())
	}
	fmt.Println("图片格式:", format)
	// 将文件指针重置到文件开头（因为 Decode 已经读取了文件）
	file.Seek(0, 0)
	fileInfo, _ := file.Stat()
	fileSize := fileInfo.Size()
	buffer := make([]byte, fileSize)
	file.Read(buffer)
	// 将文件内容进行Base64编码（去掉前缀）
	base64Data := base64.StdEncoding.EncodeToString(buffer)
	base64Data = strings.TrimPrefix(base64Data, "data:image/png;base64,")

	// 构建请求数据
	data := ReqUploadImage{
		Timestamp:   utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		OidPartner:  oidPartner,
		UserID:      userId,
		TxnSeqno:    utils.NewSonyId(),
		TxnTime:     utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		FileType:    format,
		ContextType: ContextTypeUserImage,
		FileContext: base64Data,
	}
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return "", fmt.Errorf("发送请求出错: %v", err)
	}

	// 解析响应数据获取doc_id
	// 输出响应内容
	red := RedUploadImage{}
	err = json.Unmarshal(responseData, &red)
	if err != nil {
		return "", fmt.Errorf("上传图片反序列失败: %v", err.Error())
	}
	fmt.Println("上传返回：", red)
	if red.RetCode != LianRedOk {
		return "", fmt.Errorf("上传图片失败: %v", red.RetMsg)
	}
	return red.DocID, nil
}
