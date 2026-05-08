package utils

import (
	"encoding/base64"
	"fmt"
	"math"
	"strings"
)

type AliyunMerge struct {
	BgImagePath string              //背景图片路径
	Width       int                 //背景宽度
	Height      int                 //背景高度
	ResizeRatio float64             //生成图片的缩放比例
	ImageList   []WatermarkImageDTO //图片水印列表
	TextList    []WatermarkTextDTO  //文字水印列表
}

type ResizeImageDTO struct {
	Path string //
	M    string //指定缩放的模式。
	//lfit（默认值）：等比缩放，缩放图限制为指定w与h的矩形内的最大图片。
	//mfit：等比缩放，缩放图为延伸出指定w与h的矩形框外的最小图片。
	//fill：将原图等比缩放为延伸出指定w与h的矩形框外的最小图片，之后将超出的部分进行居中裁剪。
	//pad：将原图缩放为指定w与h的矩形内的最大图片，之后使用指定颜色居中填充空白部分。
	//fixed：固定宽高，强制缩放。
	W     int    //指定目标缩放图的宽度。 [1,4096]
	H     int    //指定目标缩放图的高度。 [1,4096]
	L     int    //指定目标缩放图的最长边。[1,4096] //说明 长边是指原尺寸与目标尺寸的比值大的那条边；短边是指原尺寸与目标尺寸的比值小的那条边。例如原图为400 px*200 px，缩放为800 px*100 px。由于（400/800）<（200/100），所以在这个缩放操作中，200那条是长边，400那条是短边。
	S     int    //指定目标缩放图的最短边。[1,4096]
	Limit int    //指定当目标缩放图大于原图时是否进行缩放。1（默认值）：表示不按指定参数进行缩放，直接返回原图。 0：按指定参数进行缩放。
	Color string //当缩放模式选择为pad（缩放填充）时，可以设置填充的颜色。RGB颜色值，例如：000000表示黑色，FFFFFF表示白色。 默认值：FFFFFF（白色）
	P     int    //按百分比缩放图片。 [1,1000] 小于100为缩小，大于100为放大。
}

type WatermarkImageDTO struct {
	Path    string
	G       string //指定水印在图片中的位置。
	X       int    //[0,4096] 默认值：10 单位：像素（px）
	Y       int    //[0,4096] 默认值：10 单位：像素（px）
	Voffset int    //[-1000,1000] 默认值：0 单位：px
}

type WatermarkTextDTO struct {
	Text    string //文字内容，最多21个汉字
	Color   string //RGB颜色值，例如：000000表示黑色，FFFFFF表示白色。 默认值：000000（黑色）
	Size    int    //[0,1000] 默认值：40 单位px
	Rotate  int    //[0,360] 默认值：0，表示不旋转。
	G       string //指定水印在图片中的位置。
	X       int    //[0,4096] 默认值：10 单位：像素（px）
	Y       int    //[0,4096] 默认值：10 单位：像素（px）
	Voffset int    //[-1000,1000] 默认值：0 单位：px
}

// 生成合成图片url
func (m AliyunMerge) BuildMergeImagePath() (newImagePath string) {
	//https://dwtestsrt.oss-cn-shanghai.aliyuncs.com/material/clockin/background/a0b7f6023c50308ac6d7077fc6009794.jpg?x-oss-process=image/watermark,image_bWF0ZXJpYWwvY2xvY2tpbi9oZWFkaW1nL2hlYWQucG5nP3gtb3NzLXByb2Nlc3M9aW1hZ2UvcmVzaXplLHdfMTQyLGhfMTQyL2NpcmNsZSxyXzE0Mg,g_sw,x_49,y_150/watermark,image_bWF0ZXJpYWwvY2xvY2tpbi90aW1lLzA5MjgucG5n,g_nw,x_220,y_1070/watermark,image_dGVtcC9xcmNvZGUvMTUvMzIxMTE1OTQ3OTExODcyNTEzLnBuZw,g_se,x_70,y_112/watermark,text_5Y2B5LiA5pyI,g_nw,x_820,y_20,size_33,color_FFFFFF/watermark,text_MjQ,g_nw,x_835,y_80,size_65,color_FFFFFF/watermark,text_5Yac,g_nw,x_880,y_145,size_30,color_FFFFFF/watermark,text_5Y6G,g_nw,x_880,y_180,size_30,color_FFFFFF/watermark,text_5Y2B,g_nw,x_840,y_145,size_30,color_FFFFFF/watermark,text_5pyI,g_nw,x_840,y_180,size_30,color_FFFFFF/watermark,text_5Yid,g_nw,x_840,y_215,size_30,color_FFFFFF/watermark,text_5Y2B,g_nw,x_840,y_250,size_30,color_FFFFFF/watermark,text_5LiN55m76auY5bGx77yM5LiN6KeB5bmz5Zyw44CC5LiN57uP6ZS754K877yM5LiN5Lya5Z2a5by644CC,g_nw,x_180,y_890,size_29/watermark,text_6L-e57ut5pep6LW3,g_nw,x_60,y_1260,size_26,color_7E7E7E/watermark,text_MTI0,g_nw,x_180,y_1240,size_65,color_525252/watermark,text_5aSp,g_nw,x_300,y_1250,size_39,color_525252/watermark,text_5pep6LW36LaF6L-H,g_nw,x_360,y_1260,size_26,color_7E7E7E/watermark,text_NDc,g_nw,x_480,y_1240,size_65,color_525252/watermark,text_JeS6ug,g_nw,x_560,y_1250,size_39,color_525252/watermark,text_5pep5a6J,g_nw,x_830,y_1230,size_26,color_505050/watermark,text_5omr56CB5ZKM5oiR5LqS6YGT5pep5a6J,g_nw,x_760,y_1275,size_26,color_505050/resize,w_500,h_666/quality,q_90/format,jpg
	newImagePath = m.BgImagePath //背景图片地址
	newImagePath += "?x-oss-process=image"

	//覆盖图片
	for _, s := range m.ImageList {
		newImagePath = WatermarkImage(newImagePath, s)
	}

	//覆盖文字
	for _, t := range m.TextList {
		newImagePath = WatermarkText(newImagePath, t)
	}

	//缩放图片尺寸
	if m.ResizeRatio > 0 {
		resizeWidth := int(math.Floor(float64(m.Width) * m.ResizeRatio))
		resizeHeight := int(math.Floor(float64(m.Height) * m.ResizeRatio))
		newImagePath = ResizeImage(newImagePath, ResizeImageDTO{
			W: resizeWidth,
			H: resizeHeight,
		})
	}

	//压缩图片质量&输出图片格式
	//newImagePath += "/quality,q_90/format,jpg"
	newImagePath += "/format,jpg" //不压缩图片质量
	return
}

//图片缩放
func ResizeImage(p string, c ResizeImageDTO) string {
	p += fmt.Sprint("/resize,limit_", c.Limit)
	if c.W > 0 {
		p += fmt.Sprint(",w_", c.W)
	}
	if c.H > 0 {
		p += fmt.Sprint(",h_", c.H)
	}
	return p
}

//增加图片水印
func WatermarkImage(p string, c WatermarkImageDTO) string {
	p += fmt.Sprint("/watermark,image_", Base64UrlEncode(c.Path))
	if c.G != "" {
		p += fmt.Sprint(",g_", c.G)
	}
	p += fmt.Sprint(",x_", c.X)
	p += fmt.Sprint(",y_", c.Y)
	return p
}

//增加文字水印
func WatermarkText(p string, c WatermarkTextDTO) string {
	//文本长度不能超过21个汉字
	if len(c.Text) > 21 {
		c.Text = Substr(c.Text, 0, 21)
	}
	p += fmt.Sprint("/watermark,text_", Base64UrlEncode(c.Text))
	if c.G != "" {
		p += fmt.Sprint(",g_", c.G)
	}
	if c.X > 0 {
		p += fmt.Sprint(",x_", c.X)
	}
	if c.Y > 0 {
		p += fmt.Sprint(",y_", c.Y)
	}
	if c.Size > 0 {
		p += fmt.Sprint(",size_", c.Size)
	}
	if c.Color != "" {
		p += fmt.Sprint(",color_", c.Color)
	}
	return p
}

//在添加水印操作中，文字水印的文字内容、文字颜色、文字字体、图片水印的水印图片名称等参数需要进行URL安全的Base64编码。编码方式
//将内容编码成Base64。
//将结果中的部分编码替换。
//将结果中的加号（+）替换成短划线（-）。
//将结果中的正斜线（/）替换成下划线（_）。
//将结果中尾部的等号（=）省略。
func Base64UrlEncode(data string) string {
	uEnc := base64.URLEncoding.EncodeToString([]byte(data))
	str := strings.Replace(uEnc, "=", "", -1)
	return str
}
