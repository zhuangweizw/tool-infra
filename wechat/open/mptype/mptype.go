package mptype

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/wechat/context"
	"gitlab.richmall.com.cn/tool/infra/wechat/util"
)

const (
	getAllCategoriesURL       = "https://api.weixin.qq.com/cgi-bin/wxopen/getallcategories"
	getSettingCategoriesURL   = "https://api.weixin.qq.com/cgi-bin/wxopen/getcategory"
	getAllCategoriesByTypeURL = "https://api.weixin.qq.com/cgi-bin/wxopen/getcategoriesbytype"
	addCategoryURL            = "https://api.weixin.qq.com/cgi-bin/wxopen/addcategory"
	deleteCategoryURL         = "https://api.weixin.qq.com/cgi-bin/wxopen/deletecategory"
	modifyCategoryURL         = "https://api.weixin.qq.com/cgi-bin/wxopen/modifycategory"
	getAllCategoryNameURL     = "https://api.weixin.qq.com/wxa/get_category"
)

type Mptype struct {
	*context.Context
}

// NewMptype 实例
func NewMptype(context *context.Context) *Mptype {
	tptype := new(Mptype)
	tptype.Context = context
	return tptype
}

// -----------------------------------------------------------------------------------------------------------------
// Getallcategories 获取可设置的所有类目
// 返回
type ResGetallcategories struct {
	util.CommonError
	CategoriesList CategoriesList `json:"categories_list"` //类目信息列表
}
type CategoriesList struct {
	Categories []Categories `json:"categories"` //类目信息
}
type Categories struct {
	Id            float64   `json:"id"`             //类目 ID
	Name          string    `json:"name"`           //类目名称
	Level         float64   `json:"level"`          //类目层级
	Father        float64   `json:"father"`         //类目父级 ID
	Children      []float64 `json:"children"`       //子级类目 ID
	SensitiveType float64   `json:"sensitive_type"` //是否为敏感类目（1 为敏感类目，需要提供相应资质审核；0 为非敏感类目，无需审核）
	Qualify       Qualify   `json:"qualify"`        //sensitive_type 为 1 的类目需要提供的资质证明
}
type Qualify struct {
	ExterList []ExterList `json:"exter_list"` //	资质证明列表
	Remark    string      `json:"remark"`     //备注
}
type ExterList struct {
	Name string `json:"name"` //资质文件名称
	Url  string `json:"url"`  //资质文件示例
}

func (mptype *Mptype) Getallcategories() (res ResGetallcategories, err error) {
	var accessToken string
	accessToken, err = mptype.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getAllCategoriesURL, accessToken)
	var response []byte
	response, err = util.HTTPGet(uri)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("Getallcategories  Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// GetSettingCategories 获取已设置的所有类目
// 返回
type ResGetSettingCategories struct {
	util.CommonError
	Categories    []GetSettingCategoriesCategories `json:"categories"`     //已设置的类目信息列表
	Limit         int                              `json:"limit"`          //一个更改周期内可以添加类目的次数
	Quota         int                              `json:"quota"`          //本更改周期内还可以添加类目的次数
	CategoryLimit int                              `json:"category_limit"` //最多可以设置的类目数量
}

type GetSettingCategoriesCategories struct {
	First       int    `json:"first"`        //	一级类目 ID
	FirstName   string `json:"first_name"`   //一级类目名称
	Second      int    `json:"second"`       //二级类目 ID
	SecondName  string `json:"second_name"`  //二级类目名称
	AuditStatus int    `json:"audit_status"` //审核状态（1 审核中 2 审核不通过 3 审核通过）
	AuditReason string `json:"audit_reason"` //审核不通过的原因
}

func (mptype *Mptype) GetSettingCategories() (res ResGetSettingCategories, err error) {
	var accessToken string
	accessToken, err = mptype.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getSettingCategoriesURL, accessToken)
	var response []byte
	response, err = util.HTTPGet(uri)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetSettingCategories  Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getAllCategoriesByType 获取不同类型主体可设置的类目
// 请求
type ReqGetAllCategoriesByType struct {
	VerifyType int `json:"verify_type"` //如果不填，默认传0；个人主体是0；企业主体是1；政府是2；媒体是3；其他组织是4
}

// 返回
type ResGetAllCategoriesByType struct {
	util.CommonError
	CategoriesList CategoriesList `json:"categories_list"` //类目信息列表
}

func (mptype *Mptype) GetAllCategoriesByType(req ReqGetAllCategoriesByType) (res ResGetAllCategoriesByType, err error) {
	accessToken, err := mptype.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getAllCategoriesByTypeURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetAllCategoriesByType Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// AddCategory 添加类目
// 请求
type ReqAddCategory struct {
	Categories []AddCategoryCategories `json:"categories"` //类目信息列表
}
type AddCategoryCategories struct {
	First      int          `json:"first"`      //一级类目 ID
	Second     int          `json:"second"`     //二级类目 ID
	Certicates []Certicates `json:"certicates"` //资质信息列表。如果需要资质的类目，则该字段必填
}
type Certicates struct {
	Key         string `json:"key"`          //	资质名称
	Value       string `json:"value"`        //资质图片，要填media_id(可通过新增临时素材接口获取
	ExpireTime  string `json:"expire_time"`  //
	IsPermanent string `json:"is_permanent"` //
}

// 返回
type ResAddCategory struct {
	util.CommonError
}

func (mptype *Mptype) AddCategory(req ReqAddCategory) (res ResAddCategory, err error) {
	accessToken, err := mptype.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", addCategoryURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("AddCategory Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// DeleteCategory 删除类目
// 请求
type ReqDeleteCategory struct {
	First  int `json:"first"`  //一级类目 ID
	Second int `json:"second"` //二级类目 ID
}

// 返回
type ResDeleteCategory struct {
	util.CommonError
}

func (mptype *Mptype) DeleteCategory(req ReqDeleteCategory) (res ResDeleteCategory, err error) {
	accessToken, err := mptype.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", deleteCategoryURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("DeleteCategory Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// ModifyCategory 修改类目资质信息
// 请求
type ReqModifyCategory struct {
	First      int                        `json:"first"`      //一级类目 ID
	Second     int                        `json:"second"`     //二级类目 ID
	Certicates []ModifyCategoryCerticates `json:"certicates"` //资质信息列表
}
type ModifyCategoryCerticates struct {
	Key   string `json:"key"`   //	资质名称
	Value string `json:"value"` //资质图片，要填media_id(可通过新增临时素材接口获取
}

// 返回
type ResModifyCategory struct {
	util.CommonError
}

func (mptype *Mptype) ModifyCategory(req ReqModifyCategory) (res ResModifyCategory, err error) {
	accessToken, err := mptype.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", modifyCategoryURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("ModifyCategory Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// GetAllCategoryName 获取类目名称信息
// 返回
type ResGetAllCategoryName struct {
	util.CommonError
	CategoryList []CategoryList `json:"key"` //	类目信息列表
}
type CategoryList struct {
	FirstClass  string `json:"first_class"`  //	一级类目
	SecondClass string `json:"second_class"` //	二级类目
	ThirdClass  string `json:"third_class"`  //	三级类目
	FirstId     int    `json:"first_id"`     //	一级类目id
	SecondId    int    `json:"second_id"`    //二级类目id
	ThirdId     int    `json:"third_id"`     //	三级类目id
}

func (mptype *Mptype) GetAllCategoryName() (res ResGetAllCategoryName, err error) {
	var accessToken string
	accessToken, err = mptype.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getAllCategoryNameURL, accessToken)
	var response []byte
	response, err = util.HTTPGet(uri)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetAllCategoryName Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}
