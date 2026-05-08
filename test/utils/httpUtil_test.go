package utils

import (
	"github.com/smartystreets/assertions/should"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"testing"
)

func TestHttpImageSaveLocal(t *testing.T) {
	//Convey("下载阿里云图片", t, func() {
	//	url:="http://rm-test2.oss-cn-shanghai.aliyuncs.com/4ee08ab46a22bb6c1e20d19189e9136f.jpg"
	//	savePath := "C:/workspaces/goworkspace/projects/richmaster.cn/oms/brun/upload/"
	//	re,_ := utils.HttpImageSaveLocal(url,savePath)
	//	So(re,should.NotBeEmpty)
	//})
	Convey("下载微信头像", t, func() {
		url := "http://thirdwx.qlogo.cn/mmopen/vi_32/DYAIOgq83erW1nyiavocyuke7avFNbm7SM9gNXWvSTxVIqDZm6LJib8RFKhJYgcKpEnKibmHqM9icxzMjrf4vIuHug/132"
		savePath := "C:/workspaces/goworkspace/projects/richmaster.cn/oms/brun/upload/"
		re, _ := utils.HttpImageSaveLocal(url, savePath)
		So(re, should.NotBeEmpty)
	})
}
