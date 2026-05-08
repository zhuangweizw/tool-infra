package models

//服务商配置
type ProviderConfig struct {
	CorpId                     string `json:"corp_id"`
	CorpProviderSecret         string `json:"corp_provider_secret"`
	CorpCallbackToken          string `json:"corp_callback_token"`
	CorpCallbackEncodingAesKey string `json:"corp_callback_encoding_aeskey"`
}

//应用配置
type AppConfig struct {
	AppSuiteId            string `json:"app_suite_id"`
	AppSuiteSecret        string `json:"app_suite_secret"`
	AppSuiteCallbackToken string `json:"app_suite_callback_token"`
	AppSuiteCallbackEncodingAesKey string `json:"app_suite_callback_encoding_aeskey"`
}
