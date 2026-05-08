package imageutils

import (
	"net/url"
	"regexp"
)

// IsNetworkImage 判断给定的图片路径是否为网络图片路径
func IsNetworkImage(imagePath string) bool {
	match, _ := regexp.MatchString("^(http|https)://", imagePath)
	return match
}

// IsLocalImage 判断给定的图片路径是否为本地图片路径
func IsLocalImage(imagePath string) bool {
	return !IsNetworkImage(imagePath)
}

// ExtractImagePath 提取图片路径
func ExtractImagePath(imageURL string) (string, error) {
	u, err := url.Parse(imageURL)
	if err != nil {
		return "", err
	}

	return u.Path, nil
}
