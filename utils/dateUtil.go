package utils

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// 日期格式：模仿java中的结构体
type DateStyle string

const (
	YYYY                    = "yyyy"
	MM_DD                   = "MM-dd"
	MM_DD_F                 = "MM.dd"
	YYYYMM                  = "yyyyMM"
	YYYY_MM                 = "yyyy-MM"
	YYYY_MM_DD              = "yyyy-MM-dd"
	YYYYMMDD                = "yyyyMMdd"
	YYYYMMDDHHMMSS          = "yyyyMMddHHmmss"
	YYYYMMDDHHMM            = "yyyyMMddHHmm"
	YYYYMMDDHH              = "yyyyMMddHH"
	YYMMDDHHMM              = "yyMMddHHmm"
	MM_DD_HH_MM             = "MM-dd HH:mm"
	MM_DD_HH_MM_SS          = "MM-dd HH:mm:ss"
	YYYY_MM_DD_HH           = "yyyy-MM-dd HH"
	YYYY_MM_DD_HH_MM        = "yyyy-MM-dd HH:mm"
	YYYY_MM_DD_HH_MM_SS     = "yyyy-MM-dd HH:mm:ss"
	YYYY_MM_DD_HH_MM_SS_SSS = "yyyy-MM-dd HH:mm:ss.SSS"

	MM_DD_EN                   = "MM/dd"
	YYYY_MM_EN                 = "yyyy/MM"
	YYYY_MM_DD_EN              = "yyyy/MM/dd"
	MM_DD_HH_MM_EN             = "MM/dd HH:mm"
	MM_DD_HH_MM_SS_EN          = "MM/dd HH:mm:ss"
	YYYY_MM_DD_HH_MM_EN        = "yyyy/MM/dd HH:mm"
	YYYY_MM_DD_HH_MM_SS_EN     = "yyyy/MM/dd HH:mm:ss"
	YYYY_MM_DD_HH_MM_SS_SSS_EN = "yyyy/MM/dd HH:mm:ss.SSS"

	MM_DD_CN               = "MM月dd日"
	MM_CN                  = "MM月"
	MM                     = "MM"
	YYYY_MM_CN             = "yyyy年MM月"
	YYYY_MM_DD_CN          = "yyyy年MM月dd日"
	MM_DD_HH_MM_CN         = "MM月dd日 HH:mm"
	MM_DD_HH_MM_SS_CN      = "MM月dd日 HH:mm:ss"
	YYYY_MM_DD_HH_MM_CN    = "yyyy年MM月dd日 HH:mm"
	YYYY_MM_DD_HH_MM_SS_CN = "yyyy年MM月dd日 HH:mm:ss"

	HH          = "HH"
	HH_MM       = "HH:mm"
	HH_MM_SS    = "HH:mm:ss"
	HH_MM_SS_MS = "HH:mm:ss.SSS"
)

// 日期转字符串
func FormatDate(date time.Time, dateStyle DateStyle) string {
	if date.Unix() <= 0 {
		return ""
	}
	layout := string(dateStyle)
	layout = strings.Replace(layout, "yyyy", "2006", 1)
	layout = strings.Replace(layout, "yy", "06", 1)
	layout = strings.Replace(layout, "MM", "01", 1)
	layout = strings.Replace(layout, "dd", "02", 1)
	layout = strings.Replace(layout, "HH", "15", 1)
	layout = strings.Replace(layout, "mm", "04", 1)
	layout = strings.Replace(layout, "ss", "05", 1)
	layout = strings.Replace(layout, "SSS", "000", -1)
	return date.Format(layout)
}

/**
当前时间
format 格式化样式
*/

func CurrentDateTime(format string) string {
	now := time.Now()
	return now.Format(format)
}

// 在windows下，time.Parse()的时区和time.ParseInLocation()的时区是一致的。
// 但是在linux环境下，time.Parse()的默认时区是UTC，time.ParseInLocation()的时区默认是本地，两者如果不处理好就会导致错误。
func FormatDateTime(datetime string) time.Time {
	// t, _ := time.Parse(format, datetime)
	format := "2006-01-02 15:04:05"
	l := len(datetime)
	switch l {
	case 10:
		datetime += " 00:00:00"
	case 13:
		datetime += ":00:00"
	case 16:
		datetime += ":00"
	}
	t, _ := time.ParseInLocation(format, datetime, time.Local)
	return t
}

// FormatChineseDateTime 将中文日期字符串格式化为指定格式的日期字符串。
// 该函数接受一个包含中文年月日的日期字符串和一个符号作为参数，
// 并返回格式化后的日期字符串和一个错误（如果有的话）。
func FormatChineseDateTime(dateString, sign string) (string, error) {
	// 定义正则表达式匹配年、月、日
	re := regexp.MustCompile(`(\d{4})年(\d{1,2})月(\d{1,2})日`)
	matches := re.FindStringSubmatch(dateString)

	// 检查匹配结果是否符合预期
	if len(matches) != 4 {
		return "", fmt.Errorf("invalid date format")
	}

	// 提取匹配的年、月、日
	year := matches[1]
	monthStr := matches[2]
	dayStr := matches[3]

	// 将月份和日期转换为整数并格式化为两位数
	month, err := strconv.Atoi(monthStr)
	if err != nil {
		return "", err
	}
	day, err := strconv.Atoi(dayStr)
	if err != nil {
		return "", err
	}

	// 格式化为两位数的月份和日期
	monthStr = fmt.Sprintf("%02d", month)
	dayStr = fmt.Sprintf("%02d", day)

	// 返回格式化的日期字符串
	var signStr = fmt.Sprintf("%s%v%s%v%s", year, sign, monthStr, sign, dayStr)
	if sign == "" {
		signStr = fmt.Sprintf("%s%s%s", year, monthStr, dayStr)
	}
	return signStr, nil
}

func GetMonthStartEnd(t1 time.Time, months int) (time.Time, time.Time) {
	var t time.Time
	if months != 0 {
		t = t1.AddDate(0, months, 0)
		if t1.Month() == t.Month() || t1.Month() == t.Month()-2 {
			t = t.AddDate(0, 0, -t.Day())
		}
	} else {
		t = t1
	}
	monthStartDay := t.AddDate(0, 0, -t.Day()+1)
	monthStartTime := time.Date(monthStartDay.Year(), monthStartDay.Month(), monthStartDay.Day(), 0, 0, 0, 0, t.Location())
	monthEndDay := monthStartTime.AddDate(0, 1, -1)
	monthEndTime := time.Date(monthEndDay.Year(), monthEndDay.Month(), monthEndDay.Day(), 23, 59, 59, 0, t.Location())
	return monthStartTime, monthEndTime
}

func GetDayStartEnd(t time.Time) (time.Time, time.Time) {
	dayStartTime := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	dayEndTime := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, t.Location())
	return dayStartTime, dayEndTime
}

func GetWeekdayName(time time.Time) (name string) {
	switch time.Weekday() {
	case 0:
		name = "周日"
		break
	case 1:
		name = "周一"
		break
	case 2:
		name = "周二"
		break
	case 3:
		name = "周三"
		break
	case 4:
		name = "周四"
		break
	case 5:
		name = "周五"
		break
	case 6:
		name = "周六"
		break
	}
	return
}

func GetBigMonthName(month string) (bigMonthName string) {
	intMonth, _ := strconv.Atoi(month)
	switch intMonth {
	case 1:
		bigMonthName = "一月"
	case 2:
		bigMonthName = "二月"
	case 3:
		bigMonthName = "三月"
	case 4:
		bigMonthName = "四月"
	case 5:
		bigMonthName = "五月"
	case 6:
		bigMonthName = "六月"
	case 7:
		bigMonthName = "七月"
	case 8:
		bigMonthName = "八月"
	case 9:
		bigMonthName = "九月"
	case 10:
		bigMonthName = "十月"
	case 11:
		bigMonthName = "十一月"
	case 12:
		bigMonthName = "十二月"
	default:
		bigMonthName = "当月"
	}
	return
}

const (
	TIMEFORMAT       = "20060102150405"
	NORMALTIMEFORMAT = "2006-01-02 15:04:05"
)

// 当前时间
func GetTime() time.Time {
	return time.Now()
}

// 格式化为:20060102150405
func GetTimeString(t time.Time) string {
	return t.Format(TIMEFORMAT)
}

// 格式化为:2006-01-02 15:04:05
func GetNormalTimeString(t time.Time) string {
	return t.Format(NORMALTIMEFORMAT)
}

// 转为时间戳->秒数
func GetTimeUnix(t time.Time) int64 {
	return t.Unix()
}

// 转为时间戳->毫秒数
func GetTimeMills(t time.Time) int64 {
	return t.UnixNano() / 1e6
}

// 时间戳转时间
func GetTimeByInt(t1 int64) time.Time {
	return time.Unix(t1, 0)
}

// 字符串转时间
func GetTimeByString(timestring string) (time.Time, error) {
	return time.ParseInLocation(TIMEFORMAT, timestring, time.Local)
}

// 标准字符串转时间
func GetTimeByNormalString(timestring string) (time.Time, error) {
	return time.ParseInLocation(NORMALTIMEFORMAT, timestring, time.Local)
}

// 比较两个时间大小
func CompareTime(t1, t2 time.Time) bool {
	return t1.Before(t2)
}

// n小时后的时间字符串
func GetNextHourTime(s string, n int64) string {
	t2, _ := time.ParseInLocation(TIMEFORMAT, s, time.Local)
	t1 := t2.Add(time.Hour * time.Duration(n))
	return GetTimeString(t1)
}

// 计算俩个时间差多少小时
func GetHourDiffer(start_time, end_time string) float32 {
	var hour float32
	t1, err := time.ParseInLocation(TIMEFORMAT, start_time, time.Local)
	t2, err := time.ParseInLocation(TIMEFORMAT, end_time, time.Local)
	if err == nil && CompareTime(t1, t2) {
		diff := GetTimeUnix(t2) - GetTimeUnix(t1)
		hour = float32(diff) / 3600
		return hour
	}
	return hour
}

func GetHourDifferTime(t1, t2 time.Time) float64 {
	var hour float64
	if CompareTime(t1, t2) {
		diff := GetTimeUnix(t2) - GetTimeUnix(t1)
		hour = float64(diff) / 3600
		return hour
	}
	return hour
}

func GetMinuteDifferTime(t1, t2 time.Time) float64 {
	var minute float64
	if CompareTime(t1, t2) {
		diff := GetTimeUnix(t2) - GetTimeUnix(t1)
		minute = float64(diff) / 60
		return minute
	}
	return minute
}

func GetSecondDifferTime(t1, t2 time.Time) float64 {
	var second float64
	if CompareTime(t1, t2) {
		diff := GetTimeUnix(t2) - GetTimeUnix(t1)
		second = float64(diff)
		return second
	}
	return second
}

// 取得两个时间直接间隔的天数
func GetDayDifferTime(t1, t2 time.Time, types int) float64 {
	var day float64
	hours := GetHourDifferTime(t1, t2)
	if types == 1 { //向下取整
		day = math.Floor(hours / 24)
	} else if types == 2 { //向上取整
		day = math.Ceil(hours / 24)
	} else if types == 3 { //四舍五入
		day = math.Round(hours / 24)
	}
	return day
}

// 计算两个时间差，返回xx天xx:xx:xx格式
func GetTimeDifferCountdown(t1 time.Time, t2 time.Time, showDay bool) string {
	var (
		days        float64
		hours       float64
		minutes     float64
		seconds     float64
		leftSeconds float64
		result      string
	)

	if CompareTime(t1, t2) { //t1<t2
		//先计算剩余小时数
		t1Int := GetTimeUnix(t1)
		t2Int := GetTimeUnix(t2)
		leftSeconds = float64(t2Int - t1Int)

		if showDay {
			days = math.Floor(float64(leftSeconds) / (3600 * 24)) //天数

			leftSeconds = leftSeconds - days*3600*24        //剩余的时间
			hours = math.Floor(float64(leftSeconds) / 3600) //小时数

			leftSeconds = leftSeconds - hours*3600          //剩余的时间
			minutes = math.Floor(float64(leftSeconds) / 60) //分钟数

			seconds = leftSeconds - minutes*60 //剩余的时间

			result = fmt.Sprintf("%v天 %02d:%02d:%02d", days, int(hours), int(minutes), int(seconds))
		} else {
			hours = math.Floor(float64(leftSeconds) / 3600) //小时数

			leftSeconds = leftSeconds - hours*3600          //剩余的时间
			minutes = math.Floor(float64(leftSeconds) / 60) //分钟数

			seconds = leftSeconds - minutes*60 //剩余的时间
			result = fmt.Sprintf("%02d:%02d:%02d", int(hours), int(minutes), int(seconds))
		}

	}
	return result
}

// 判断当前时间是否是整点
func Checkhours() bool {
	_, m, s := GetTime().Clock()
	if m == s && m == 0 && s == 0 {
		return true
	}
	return false
}

func AddDays(t time.Time, day int) time.Time {
	dd, _ := time.ParseDuration("24h")
	dd1 := t.Add(dd * time.Duration(day))
	return dd1
}

func AddHours(t time.Time, hour int) time.Time {
	dd, _ := time.ParseDuration("1h")
	dd1 := t.Add(dd * time.Duration(hour))
	return dd1
}

func GetMonthStartAndEnd(yearMonth string) (string, string) {

	timeLayout := "2006-01-02 15:04:05"
	loc, _ := time.LoadLocation("Local")
	theTime, _ := time.ParseInLocation(timeLayout, yearMonth+"-01 00:00:00", loc)
	yInt := theTime.Year()
	mInt := theTime.Month()

	t1 := time.Date(yInt, mInt, 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
	t2 := time.Date(yInt, mInt+1, 0, 0, 0, 0, 0, time.Local).Format("2006-01-02")
	//result := map[string]string{"start": t1, "end": t2,}
	return t1, t2
}

func GetAge(birthday time.Time) string {
	var ageStr string
	if !birthday.IsZero() {
		ageStr = NumberToString(GetAgeInt(birthday))
	} else {
		ageStr = "--"
	}
	return ageStr
}

func GetAgeInt(birthday time.Time) int {
	var age int
	if !birthday.IsZero() {
		currentDate := time.Now()
		age = currentDate.Year() - birthday.Year()

		if currentDate.Month() < birthday.Month() {
			age--
		} else if currentDate.Month() == birthday.Month() {
			// 月份相同但日期未到，年龄减1
			if currentDate.Day() < birthday.Day() {
				age--
			}
		}
	}
	return age
}

// 取数组最小值
func MiniStrting(str []string) string {
	minStr := str[0]
	for i := 1; i < len(str); i++ {
		if str[i] < minStr {
			minStr = str[i]
		}
	}
	return minStr
}

func MaxStrting(str []string) string {
	maxStr := str[0]
	for i := 1; i < len(str); i++ {
		if str[i] > maxStr {
			maxStr = str[i]
		}
	}
	return maxStr
}

// 格式化开始时间
func ParseStringStartTime(startTime string) string {
	l := len(startTime)
	switch l {
	case 10:
		startTime += " 00:00:00"
	case 13:
		startTime += ":00:00"
	case 16:
		startTime += ":00"
	}
	return startTime
}

// 格式化结算时间
func ParseStringEndTime(endTime string) string {
	l := len(endTime)
	switch l {
	case 10:
		endTime += " 23:59:59"
	case 13:
		endTime += ":00:00"
	case 16:
		endTime += ":00"
	}
	return endTime
}

// 获取month之前月份的月末
func GetMonthToday(t time.Time, month int) time.Time {
	// 判断天数范围 小于等于28天的计算,覆盖大多数情况
	if t.Day() <= 28 {
		return t.AddDate(0, -month, 0)
	}
	// 月份的天数数组
	monthDay := [13]int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	// 计算目标所在日期
	target := t.AddDate(0, 0, 1-t.Day()).AddDate(0, -month, 0)
	// 计算当月最大天数
	targetDay := monthDay[target.Month()]
	// 计算闰年
	if target.Month() == time.February && (target.Year()%400 == 0 || (target.Year()%100 != 0 && target.Year()%4 == 0)) {
		targetDay++
	}
	if t.Day() > targetDay {
		return target.AddDate(0, 0, targetDay-1)
	}
	return target.AddDate(0, 0, t.Day()-1)
}

// 获取某周的开始和结束时间,week为0本周,-1上周，1下周以此类推
func WeekIntervalTime(date time.Time, week int) (startTime, endTime time.Time) {
	offset := int(time.Monday - date.Weekday())
	//周日做特殊判断 因为time.Monday = 0
	if offset > 0 {
		offset = -6
	}
	year, month, day := date.Date()
	thisWeek := time.Date(year, month, day, 0, 0, 0, 0, time.Local)
	startTime = thisWeek.AddDate(0, 0, offset+7*week)
	endTime = thisWeek.AddDate(0, 0, offset+6+7*week)

	return startTime, endTime
}

// GetLocalTimeForMongo mongodb默认使用的是UTC时间,所以需要转换成本地时间
func GetLocalTimeForMongo(sourceTime time.Time) time.Time {
	layout := "2006-01-02 15:04:05"
	localTime := FormatDate(sourceTime, YYYY_MM_DD_HH_MM_SS)

	loc, _ := time.LoadLocation("Local")
	// 解析本地时间
	t, _ := time.ParseInLocation(layout, localTime, loc)
	// 获取偏移量
	_, offset := t.Zone()
	// 将本地时间转换为 UTC 时间
	utcTime := t.UTC().Add(time.Duration(offset) * time.Second)
	return utcTime
}

// GetLastMonthRange 获取上月的起止时间
func GetLastMonthRange() (start, end time.Time) {
	now := time.Now()
	// 获取本月第一天
	currentMonthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	// 上月结束时间 = 本月开始时间 - 1纳秒
	lastMonthEnd := currentMonthStart.Add(-time.Nanosecond)
	// 上月开始时间 = 上月结束时间的月初
	lastMonthStart := time.Date(lastMonthEnd.Year(), lastMonthEnd.Month(), 1, 0, 0, 0, 0, lastMonthEnd.Location())

	return lastMonthStart, lastMonthEnd
}

// GetLastMonthRangeWithFormat 获取格式化的上月起止时间字符串
func GetLastMonthRangeWithFormat(layout DateStyle) (start, end string) {
	startTime, endTime := GetLastMonthRange()
	if layout == "" {
		layout = YYYY_MM_DD
	}
	return FormatDate(startTime, layout), FormatDate(endTime, layout)
}

// GetThisMonthRange 获取格式化的本月起止时间
func GetThisMonthRange() (start, end time.Time) {
	now := time.Now()
	// 获取本月第一天
	currentMonthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	// 本月结束时间 = 本月第一天 + 1个月 - 1纳秒
	currentMonthEnd := currentMonthStart.AddDate(0, 1, -1)

	return currentMonthStart, currentMonthEnd
}

// GetThisMonthRangeWithFormat 获取格式化的本月起止时间字符串
func GetThisMonthRangeWithFormat(layout DateStyle) (start, end string) {
	startTime, endTime := GetThisMonthRange()
	if layout == "" {
		layout = YYYY_MM_DD
	}
	return FormatDate(startTime, layout), FormatDate(endTime, layout)
}
