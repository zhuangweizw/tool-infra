package utils

import (
	"flag"
	"fmt"
	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"github.com/nfnt/resize"
	"github.com/sirupsen/logrus"
	"gitlab.richmall.com.cn/tool/infra/base"
	"golang.org/x/image/font"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"io/ioutil"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path"
	"strings"
	"time"
)

var (
	dpi = flag.Float64("dpi", 90, "screen resolution in Dots Per Inch")
	//fontfile = flag.String("fontfile", "C:/goworkspace/downimage/image/font/Microsoft-YaHei-Regular.ttc", "filename of the ttf font")
	hinting = flag.String("hinting", "none", "none | full")
	//size     = flag.Float64("size", 20, "font size in points")
	spacing = flag.Float64("spacing", 1.5, "line spacing (e.g. 2 means double spaced)")
	//wonb     = flag.Bool("whiteonblack", false, "white text on a black background")
	fontfiles   []string          //字体列表
	pathSetting *base.PathSetting //项目路径配置
)

type Merge struct {
	Path        string     //需生成的新图片的路径
	ResizeRatio float64    //生成图片的缩放比例
	Width       int        //背景宽度
	Height      int        //背景高度
	BgImagePath string     //背景图片路径
	ImageList   []ImageDTO //覆盖图片列表
	TextList    []TextDTO  //覆盖文字列表
	Compress    bool       //合成的图片是否压缩
}

type postion int //文字对齐方式
const (
	Left   postion = iota //左对齐
	Center                //居中对齐
	Right                 //右对齐
	Follow                //紧随上一段文字
)

type weight int //文字粗细
const (
	Regular weight = iota //
	Semilight
	Light
	Semibold
	Bold
	Heavy
)

type TextDTO struct {
	Text        string
	Size        int
	Weight      weight
	Color       color.RGBA
	Width       int
	Height      int
	XPos        int
	YPos        int
	Postion     postion
	PrevRight   int //上一段文字的右边界值
	FollowWidth int //follow的时候左边到前一段文字距离
}

type ImageDTO struct {
	Path    string
	XPos    int
	YPos    int
	RWidth  int
	RHeight int
	Circle  bool
}

type imageRenderDTO struct {
	Rect image.Rectangle
	Src  image.Image
	Sp   image.Point
	Op   draw.Op
}

// 合成图片
func (m Merge) ImageMerger() (newImagePath string, err error) {
	pathSetting = base.GetPathSetting()
	fontfiles = []string{
		pathSetting.Static + "font/Microsoft-YaHei-Regular.ttc",
		pathSetting.Static + "font/Microsoft-YaHei-Semilight.ttc",
		pathSetting.Static + "font/Microsoft-YaHei-Light.ttc",
		pathSetting.Static + "font/Microsoft-YaHei-Semibold.ttc",
		pathSetting.Static + "font/Microsoft-YaHei-Bold.ttc",
		pathSetting.Static + "font/Microsoft-YaHei-Heavy.ttc",
	}

	file, err := os.Create(m.Path)
	if err != nil {
		defer file.Close()
		return
	}
	defer file.Close()

	//生成新图片
	jpg := image.NewRGBA(image.Rect(0, 0, m.Width, m.Height))

	//覆盖图片
	for _, s := range m.ImageList {
		err = imageRender(jpg, s)
		if err != nil {
			return
		}
	}

	//覆盖文字
	var prevRight = 0 //上一段文字的右边界
	for _, t := range m.TextList {
		t.PrevRight = prevRight
		prevRight, err = textRender(jpg, t)
		if err != nil {
			return
		}
	}

	//压缩图片尺寸
	//if m.ResizeRatio > 0 {
	//	ResizeWidth := math.Floor(float64(m.Width) * m.ResizeRatio)
	//	ResizeHeight := math.Floor(float64(m.Height) * m.ResizeRatio)
	//	jpg = resize.Thumbnail(uint(ResizeWidth), uint(ResizeHeight), jpg, resize.NearestNeighbor) //resize.Bicubic--这里选择结果图片清晰度和体积都居中的方式，Lanczos3最清晰，体积最大
	//}

	if err = png.Encode(file, jpg); err != nil {
		return
	}

	var (
		ResizeWidth  int
		ResizeHeight int
	)
	if m.ResizeRatio > 0 {
		ResizeWidth = int(math.Floor(float64(m.Width) * m.ResizeRatio))
		ResizeHeight = int(math.Floor(float64(m.Height) * m.ResizeRatio))
	} else {
		ResizeWidth = m.Width
		ResizeHeight = m.Height
	}

	if m.Compress {
		logrus.Warnf("打卡测速：开始压缩，%+v", time.Now())
		if err = ImageCompresser(ResizeWidth, ResizeHeight, m.Path, newImagePath); err != nil {
			return
		}
		logrus.Warnf("打卡测速：压缩完成，%+v", time.Now())
	} else {
		newImagePath = m.Path
	}
	return
}

// 打开图片
func imageOpener(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		defer file.Close()
		return nil, err
	}
	defer file.Close()

	var img image.Image
	if strings.Contains(path, ".png") {
		img, err = png.Decode(file)
	} else if strings.Contains(path, ".jpg") {
		img, err = jpeg.Decode(file)
	}
	return img, err
}

// 覆盖图片到底片上
func imageRender(jpg *image.RGBA, s ImageDTO) error {

	img, err := imageOpener(s.Path)
	if err != nil {
		return err
	}
	if s.RWidth > 0 && s.RHeight > 0 {
		img = resize.Resize(uint(s.RWidth), uint(s.RHeight), img, resize.Lanczos3) //缩放/压缩图片,Lanczos3最清晰，体积最大
	}

	if s.Circle { //如果需要生成圆形图片
		w := img.Bounds().Max.X - img.Bounds().Min.X
		h := img.Bounds().Max.Y - img.Bounds().Min.Y

		d := w
		if w > h {
			d = h
		}

		maskImg := circleMask(d)

		draw.DrawMask(jpg, img.Bounds().Add(image.Pt(s.XPos, s.YPos)), img, image.Pt((w-d)/2, (h-d)/2), maskImg, image.Pt(0, 0), draw.Over)

	} else {
		dto := imageRenderDTO{
			Rect: img.Bounds().Add(image.Pt(s.XPos, s.YPos)), //覆盖图片在底片上的位置
			Src:  img,                                        //需覆盖的图片
			Sp:   img.Bounds().Min,                           //覆盖图片的起始位置 img.Bounds().Min 表示图片起始点(0,0) image.ZP 也表示0,0
			Op:   draw.Over,                                  //draw.Over 保持覆盖图片透明度
		}
		draw.Draw(jpg, dto.Rect, dto.Src, dto.Sp, dto.Op) //截取图片的一部分
	}

	return nil
}

// 覆盖文字到底片上
func textRender(jpg *image.RGBA, t TextDTO) (int, error) {

	flag.Parse()
	fontBytes, err := ioutil.ReadFile(fontfiles[t.Weight])
	if err != nil {
		return 0, err
	}
	f, err := freetype.ParseFont(fontBytes)
	if err != nil {
		return 0, err
	}

	//字体颜色
	fg := image.NewUniform(t.Color) //color.RGBA{255, 255, 255, 0xff}

	c := freetype.NewContext()
	c.SetDPI(*dpi)
	c.SetFont(f)
	c.SetFontSize(float64(t.Size))
	c.SetClip(jpg.Bounds())
	c.SetDst(jpg)
	c.SetSrc(fg)

	switch *hinting {
	default:
		c.SetHinting(font.HintingNone)
	case "full":
		c.SetHinting(font.HintingFull)
	}

	var (
		prevRight int
		textWidth int
	)
	//if t.Width > 0 { //外部传入的文字内容固定宽度（非文字内容实际长度）
	//	textWidth = t.Width
	//} else {
	textWidth, _ = calcTextWidth(fontBytes, t) //根据文字内容获取实际长度
	//}
	switch t.Postion {
	case Center:
		prevRight = t.XPos + int(math.Floor(float64(textWidth/2)))
		t.XPos = t.XPos - int(math.Floor(float64(textWidth/2)))
		break
	case Right:
		prevRight = jpg.Bounds().Max.X - t.XPos
		t.XPos = jpg.Bounds().Max.X - t.XPos - textWidth
		break
	case Follow:
		t.XPos = t.PrevRight + 5
		prevRight = t.XPos + textWidth
		break
	default:
		prevRight = t.XPos + textWidth
		break
	}

	_, err = c.DrawString(t.Text, freetype.Pt(t.XPos, t.YPos))
	if err != nil {
		return 0, err
	}

	return prevRight, nil
}

// 取得文字长度
func calcTextWidth(b []byte, t TextDTO) (int, error) {
	flag.Parse()
	f, err := truetype.Parse(b)
	if err != nil {
		log.Println(err)
		return 0, err
	}

	opts := truetype.Options{}
	opts.Size = float64(t.Size)
	opts.DPI = *dpi
	face := truetype.NewFace(f, &opts)

	var twidthf int
	for _, x := range t.Text {
		awidth, ok := face.GlyphAdvance(rune(x))
		if ok != true {
			log.Println(err)
			return 0, err
		}
		iwidthf := int(float64(awidth) / 64)
		//fmt.Println("iwidthf", iwidthf)

		twidthf += iwidthf
		//fmt.Println("twidthf", twidthf)

		//pt := freetype.Pt(i*250+(125-iwidthf/2), 128)
		//c.DrawString(string(x), pt)

		//fmt.Println("awidth", awidth)
	}
	return twidthf, nil
}

// 图片圆角处理
func circleMask(d int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, d, d))

	for x := 0; x < d; x++ {
		for y := 0; y < d; y++ {
			dis := math.Sqrt(math.Pow(float64(x-d/2), 2) + math.Pow(float64(y-d/2), 2))
			if dis > float64(d)/2 {
				img.Set(x, y, color.RGBA{255, 255, 255, 0})
			} else {
				img.Set(x, y, color.RGBA{0, 0, 255, 255})
			}
		}
	}
	return img
}

// 压缩图片
func ImageCompresser(width int, height int, sourceImagePath1 string, dstImagePath2 string) (err error) {
	cmd := exec.Command("convert", "-resize", fmt.Sprintf("%dx%d!", width, height), sourceImagePath1, dstImagePath2)

	stdout, err1 := cmd.StdoutPipe()
	if err1 != nil { //获取输出对象，可以从该对象中读取输出结果
		//log.Fatal(err)
		err = err1
		return
	}

	defer stdout.Close()                // 保证关闭输出流
	if err2 := cmd.Run(); err2 != nil { // 开始指定命令并且等待他执行结束，如果命令能够成功执行完毕，则返回nil，否则的话边会产生错误
		//log.Fatal(err)
		err = err2
		return
	}

	//Start() //使某个命令开始执行，但是并不等到他执行结束，这点和Run命令有区别．然后使用Wait方法等待命令执行完毕并且释放响应的资源

	//if out,err3 := cmd.CombinedOutput(); err3 != nil {
	//	err = err3
	//	return
	//}

	//if _, err := ioutil.ReadAll(stdout); err != nil { // 读取输出结果
	//	//log.Fatal(err)
	//	return
	//} else {
	//	//log.Println(string(opBytes))
	//}
	return
}

// 压缩图片
//func GetCompressImage(srcImage, dstImage string, quality uint) error {
//	//初始化imagick对象
//	imagick.Initialize()
//	defer imagick.Terminate()
//	var err error
//	//创建新的MagicWand
//	mw := imagick.NewMagickWand()
//	//读取文件
//	err = mw.ReadImage(srcImage)
//	if err != nil {
//		fmt.Println("error1!")
//		return err
//	}
//	//得到并重设图片大小
//	width := mw.GetImageWidth()
//	height := mw.GetImageHeight()
//
//	hWidth := uint(width / 2)
//	hHeight := uint(height / 2)
//
//	err = mw.ResizeImage(hWidth, hHeight, imagick.FILTER_LANCZOS, 1)
//	if err != nil {
//		fmt.Println("error2!")
//		return err
//	}
//	//改变图片质量
//	err = mw.SetImageCompressionQuality(quality)
//	if err != nil {
//		fmt.Println("error3!")
//		return err
//	}
//	//导出图片
//	mw.WriteImage(dstImage)
//	return err
//}

//缩放图片
//func ImageResizer(img image.Image,width uint,height uint) image.Image  {
//	img = resize.Resize(width, height, img, resize.Lanczos3)
//	return  img
//}

// 取得图片的实际扩展名
func GetImgExt(file string) (ext string, err error) {
	var headerByte []byte
	headerByte = make([]byte, 8)
	fd, err := os.Open(file)
	if err != nil {
		return "", err
	}

	defer fd.Close()
	_, err = fd.Read(headerByte)
	if err != nil {
		return "", err
	}
	xStr := fmt.Sprintf("%x", headerByte)
	switch {
	case xStr == "89504e470d0a1a0a":
		ext = ".png"
	case xStr == "0000010001002020":
		ext = ".ico"
	case xStr == "0000020001002020":
		ext = ".cur"
	case xStr[:12] == "474946383961" || xStr[:12] == "474946383761":
		ext = ".gif"
	case xStr[:10] == "0000020000" || xStr[:10] == "0000100000":
		ext = ".tga"
	case xStr[:8] == "464f524d":
		ext = ".iff"
	case xStr[:8] == "52494646":
		ext = ".ani"
	case xStr[:4] == "4d4d" || xStr[:4] == "4949":
		ext = ".tiff"
	case xStr[:4] == "424d":
		ext = ".bmp"
	case xStr[:4] == "ffd8":
		ext = ".jpg"
	case xStr[:2] == "0a":
		ext = ".pcx"
	default:
		ext = ""
	}
	return ext, nil
}

/*
imgUrl:图片url
savePath:图片本地目录
localPath:图片本地路径
*/
func HttpImageSaveLocal(imgUrl string, savePath string) (localPath string, err error) {
	if savePath == "" {
		return "", fmt.Errorf("路径错误")
	}
	if err = PathNotExistsAndCreate(savePath); err != nil {
		return "", fmt.Errorf("目录创建失败，", savePath)
	}

	localPath = savePath + Md5V(imgUrl)
	//取到文件扩展名
	ext := path.Ext(imgUrl)
	if ext != "" {
		//去掉扩展名后面的问号和参数
		if strings.Contains(ext, "?") {
			ext = strings.Split(ext, "?")[0]
		}
		if strings.Contains(ext, "&") {
			ext = strings.Split(ext, "&")[0]
		}
		localPath += ext
		//判断文件是否存在
		if _, err := os.Stat(localPath); err == nil {
			return localPath, err
		}
	} else {
		//图片格式列表
		imgExtList := []string{".jpg", ".png", ".mp4"}
		for _, ext1 := range imgExtList {
			localPath1 := savePath + Md5V(imgUrl) + ext1
			//判断文件是否存在
			if _, err := os.Stat(localPath1); err == nil {
				return localPath1, err
			}
		}
	}

	//下载图片
	res, err := http.Get(imgUrl)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	file, err := os.Create(localPath)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(file, res.Body)
	file.Close()

	//如果没有扩展名，需重命名文件
	if ext == "" {
		//取得图片的实际文件格式
		if ext, err = GetImgExt(localPath); err != nil {
			return "", err
		}

		// 重命名图片
		if err = os.Rename(localPath, localPath+ext); err != nil {
			return "", err
		}
		localPath += ext
	}
	return
}

type QrCodeS struct {
	Width    int
	Height   int
	Level    qr.ErrorCorrectionLevel
	Mode     qr.Encoding
	DirPath  string //自定义图片地址
	FileName string //自定义图片名称（包含后缀名）
}

// 生成二维码
func (q QrCodeS) NewQrCode(url string) (path string, err error) {
	if q.Width == 0 {
		q.Width = 300
	}
	if q.Height == 0 {
		q.Height = 300
	}
	if q.Level == 0 {
		q.Level = 1
	}
	if q.DirPath == "" {
		q.DirPath = fmt.Sprint(base.GetPathSetting().Upload, "temp/qrcode/", RandomSmsVerify(2), "/")
	}
	// 如果目录不存在则创建目录
	if err = PathNotExistsAndCreate(q.DirPath); err != nil {
		return
	}
	if q.FileName == "" {
		q.FileName = NewSonyId() + ".png"
	}

	qrCode, err := qr.Encode(url, q.Level, q.Mode)
	if err != nil {
		return
	}
	qrCode, err = barcode.Scale(qrCode, q.Width, q.Height)
	if err != nil {
		return
	}

	//完整本地路径
	path = q.DirPath + q.FileName
	file, _ := os.Create(path)
	defer file.Close()

	if err = png.Encode(file, qrCode); err != nil {
		return
	}
	return
}

/**
 * 颜色代码转换为RGB
 * input int
 * output int red, green, blue
 **/
func ColorToRGB(color int) (red, green, blue int) {
	red = color >> 16
	green = (color & 0x00FF00) >> 8
	blue = color & 0x0000FF
	return
}
