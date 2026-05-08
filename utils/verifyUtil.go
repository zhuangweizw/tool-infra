package utils

import (
	"fmt"
	"regexp"
)

func VerifyPhone(phone string) bool {
	if len(phone) != 11 {
		return false
	}
	match, _ := regexp.MatchString("\\d{11}", phone)
	return match
}

func VerifyEmail(email string) bool {
	if email == "" {
		return false
	}
	//emailRegex := regexp.MustCompile(`(?i)email`)
	//match := emailRegex.MatchString(email)
	var validID = regexp.MustCompile(`(?i)email`)
	fmt.Println(validID.MatchString("dingz21@gmail.com"))
	fmt.Println(validID.MatchString("eve[7]"))
	fmt.Println(validID.MatchString("Job[48]"))
	fmt.Println(validID.MatchString("snakey"))
	//return match
	return false
}
