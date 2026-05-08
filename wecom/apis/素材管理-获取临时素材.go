package apis

import (
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"io"
	"net/http"
	"os"
)

// ReqMediaGet 获取临时素材请求
type ReqGetMedia struct {
	MediaId  string `json:"media_id"`
	SavePath string `json:"save_path"`
}

func (c *ApiClient) ExecGetMedia(req ReqGetMedia) string {
	//token, _ := c.GetToken()
	//url := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/media/get?access_token=%v&media_id=%v", token, req.MediaId)
	wxUrlWithToken := c.composeWXURLWithToken("/cgi-bin/media/get", req, true)
	url := fmt.Sprint(wxUrlWithToken.String(), "&media_id=", req.MediaId)
	//localPath, _ := utils.HttpImageSaveLocal(url, req.SavePath)
	fileLocalPath := saveMediaToLocal(url, req.MediaId, req.SavePath)
	fmt.Println(fileLocalPath)
	return fileLocalPath
}

func saveMediaToLocal(url, mediaId, localDir string) string {
	if localDir == "" {
		return ""
	}
	if err := utils.PathNotExistsAndCreate(localDir); err != nil {
		return ""
	}

	// 创建一个http请求的Client
	client := http.DefaultClient

	// 创建一个GET请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("创建请求失败:", err)
		return ""
	}

	// 发送请求并获取响应
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("发送请求失败:", err)
		return ""
	}
	defer resp.Body.Close()

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		fmt.Println("响应状态码:", resp.StatusCode)
		return ""
	}

	// 获取Header中的扩展名
	contentType := resp.Header.Get("Content-Type")
	extension := getExtensionFromContentType(contentType)
	if extension == "" {
		//extension = "unknown" // 如果没有找到扩展名，可以设定一个默认值
	}

	fileName := localDir + mediaId + extension
	fmt.Println("文件名:", fileName)

	file, err := os.Create(fileName)
	if err != nil {
		return ""
	}
	_, err = io.Copy(file, resp.Body)
	file.Close()
	return fileName
}

// 从Content-Type的Header中提取扩展名
func getExtensionFromContentType(contentType string) string {
	// 这里的实现可以根据实际需要来定制，例如根据Content-Type的值来判断文件类型
	switch contentType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "audio/mpeg":
		return ".mp3"
	case "audio/amr":
		return ".amr"
	case "video/mp4", "video/mpeg4":
		return ".mp4"
	case "application/pdf":
		return ".pdf"
	case "application/vnd.ms-excel":
		return ".xls"
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return ".xlsx"
	case "application/vnd.ms-powerpoint":
		return ".ppt"
	case "application/vnd.openxmlformats-officedocument.presentationml.presentation":
		return ".pptx"
	case "application/vnd.ms-word":
		return ".doc"
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return ".docx"
	default:
		return ""
	}
}
