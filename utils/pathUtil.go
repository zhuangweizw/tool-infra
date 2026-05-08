package utils

import (
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/base"
	"os"
	"path"
)

// 判断文件夹是否存在
func PathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// 判断文件夹是否存在，不存在就创建
func PathNotExistsAndCreate(path string) (err error) {
	exist, err := PathExists(path)
	if err != nil {
		return
	}
	if !exist {
		// 创建文件夹
		err = os.MkdirAll(path, os.ModePerm)
	}
	return
}

// 取得模块对应的缓存目录，一般用于缓存会多次复用的图片，如打卡背景图片，微信头像图片等
func GetCachePath(moduleName string) string {
	uploadPath := base.GetPathSetting().Upload
	cachePath := fmt.Sprint(uploadPath, "cache/", moduleName, "/")
	if err := PathNotExistsAndCreate(path.Dir(cachePath)); err != nil {
		return ""
	}
	return cachePath
}

// 取得临时目录,一般用于临时缓存一次性使用的图片
func GetTempPath(moduleName string) string {
	uploadPath := base.GetPathSetting().Upload
	tempPath := fmt.Sprint(uploadPath, "temp/", moduleName, "/", RandomSmsVerify(2), "/")
	if err := PathNotExistsAndCreate(path.Dir(tempPath)); err != nil {
		return ""
	}
	return tempPath
}
