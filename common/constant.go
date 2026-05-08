package common

const DefaulId = "K100001"

const (
	SYS_STATUS_BACK_2 = -2 //删除
	SYS_STATUS_BACK_1 = -1 // 已删除
	SYS_STATUS_1      = 1  //启用    已上架
	SYS_STATUS_0      = 0  //未启用 待上架
	SYS_STATUS_2      = 2  //禁用 已下架 离职
	SYS_STATUS_4      = 4
	SYS_STATUS_5      = 5
	TimeDefault       = "0000-00-00 00:00:00"
)

var StatusArr = map[int]string{-1: "已删除", 1: "启用", 0: "未启用", 2: "禁用"}
var StatusMallArr = map[int]string{-1: "已删除", 1: "已上架", 0: "待上架", 2: "已下架"}
var StatusStaffArr = map[int]string{-1: "已删除", 1: "在职", 0: "停职", 2: "离职"}
var StatusWecomArr = map[int]string{-1: "已删除", 1: "已激活", 0: "未同步", 2: "已禁用", 4: "未激活", 5: "退出企业"}
var StatusSelect = []int{1, 2, 0}
var StatusExportArr = map[int]string{0: "未启动", 10: "启动中", -10: "执行失败", 100: "执行成功"}
var TypesExportArr = map[string]string{"ShopOrder": "商品订单"}

const (
	StatusWhereAll     = "all"     //全部
	StatusWhereEnable  = "enable"  //启用
	StatusWhereDisable = "disable" //未启用 未上架
	StatusWhereUnable  = "unable"  //禁用 已下架
)

const (
	SysYes int8 = 1 //是
	SysNo  int8 = 0 //否
)

const (
	SysSexUnknown = 0 //未知
	SysSexMale    = 1 //男
	SysSexFemale  = 2 //女
)

var SexMap = map[int]string{SysSexUnknown: "未知", SysSexMale: "男", SysSexFemale: "女"}

const (
	LangCN = "CN"
	LangHK = "HK"
)

type Count struct {
	Count int `json:"count"`
}

type Sum struct {
	Sum int `json:"sum"`
}
type SumF struct {
	Sum    float64 `json:"sum"`
	Total1 float64 `json:"total1"`
	Total2 float64 `json:"total2"`
	Total3 float64 `json:"total3"`
}

type AliConfig struct {
	AccessId  string `json:"accessId"`
	AccessKey string `json:"accessKey"`
	EndPoint  string `json:"endpoint"`
}
