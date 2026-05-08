package wecom

import (
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/wecom/apis"
	"gitlab.richmall.com.cn/tool/infra/wecom/callbacks"
	"sync"
)

// sdk 调用入口
var Sdk = &sdk{
	mutex:                     sync.RWMutex{},
	ThirdAuthCorpsClient:      make(map[string]*apis.ApiClient),
	CustomizedAuthCorpsClient: make(map[string]*apis.ApiClient),
	SelfAuthCorpsClient:       make(map[string]*apis.ApiClient),
	//通讯录client
	UserAuthCorpsClient: make(map[string]*apis.ApiClient),
	UserCallback:        make(map[string]*callbacks.CallBackHandler),
	//客服 client
	KfAuthCorpsClient: make(map[string]*apis.ApiClient),
	KfCallback:        make(map[string]*callbacks.CallBackHandler),
}

type sdk struct {
	mutex sync.RWMutex

	// 服务商的回调处理和Api客户端
	ProviderCallback *callbacks.CallBackHandler // 服务商回调解析 [配置位置：服务商后台 -> 应用管理 -> 通用开发参数 -> 系统事件接收URL]
	ProviderClient   *apis.ApiClient            // 服务商客户端，用于服务商级别的接口调用，比如登录授权、推广二维码等

	// 第三方应用的回调处理和Api客户端
	ThirdAppCallback     *callbacks.CallBackHandler // 第三方应用回调解析 [配置位置：服务商后台 -> 应用管理 -> 网页应用 -> 数据回调URL和指令回调URL]
	ThirdAppClient       *apis.ApiClient            // 第三方应用客户端，用于获取第三方应用的预授权码，获取授权企业信息等
	ThirdAuthCorpsClient map[string]*apis.ApiClient // 第三方应用授权企业客户端，用于操作授权企业相关接口，如通讯录管理，消息推送等

	// 自建应用代开发的回调处理和Api客户端
	CustomizedTemplateCallback *callbacks.CallBackHandler // 自建应用代开发模板回调解析
	CustomizedAppClient        *apis.ApiClient            // 自建应用代开发客户端，用于获取第三方应用的预授权码，获取授权企业信息等
	CustomizedAuthCorpsClient  map[string]*apis.ApiClient // 代发开应用授权企业客户端，用于操作授权企业相关接口，如通讯录管理，消息推送等

	// 自建应用回调
	SelfAppCallback     map[string]*callbacks.CallBackHandler // 自建应用回调解析
	SelfAuthCorpsClient map[string]*apis.ApiClient            //自建应用授权企业客户端
	UserCallback        map[string]*callbacks.CallBackHandler // 通讯录回调解析
	UserAuthCorpsClient map[string]*apis.ApiClient            //通讯录客户端
	KfCallback          map[string]*callbacks.CallBackHandler // 客服回调解析
	KfAuthCorpsClient   map[string]*apis.ApiClient            //客服客户端
	// 第三方小程序的回调处理
	ThirdMiniCallback *callbacks.CallBackHandler // 第三方小程序回调解析，如果第三方应用需要使用发微信小程序功能，需要先配置一个第三方小程序绑定微信小程序

	apis.Options
}

// 服务商：设置服务商回调token和加密key (如果要处理微信回调, 这一步是必须的)
func (s *sdk) NewProviderCallbackHandler(token, encodingAESKey string) error {
	if token == "" || encodingAESKey == "" {
		return fmt.Errorf("传参不能为空")
	}

	var err error
	s.ProviderCallback, err = callbacks.NewCallbackHandler(token, encodingAESKey)

	return err
}

// 服务商：API客户端初始化
func (s *sdk) NewProviderApiClient(corpId, corpProviderSecret string) {
	s.Options.DcsAppSuiteTicket = DcsAppSuiteTicketByDb{}
	s.ProviderClient = apis.NewProviderApiClient(corpId, corpProviderSecret, s.Options)
}

// 第三方应用：设置第三方应用回调token和加密key (如果要处理微信回调, 这一步是必须的)
func (s *sdk) NewThirdAppCallbackHandler(token, encodingAESKey string) error {
	if token == "" || encodingAESKey == "" {
		return fmt.Errorf("传参不能为空")
	}

	var err error
	s.ThirdAppCallback, err = callbacks.NewCallbackHandler(token, encodingAESKey)

	return err
}

// 第三方应用：API客户端初始化
func (s *sdk) NewThirdAppApiClient(corpId, appSuiteID, appSuiteSecret, appSuiteTicket string) {
	s.ThirdAppClient = apis.NewThirdAppApiClient(corpId, appSuiteID, appSuiteSecret, appSuiteTicket, s.Options)
}

// 第三方应用：授权企业API客户端初始化
func (s *sdk) NewThirdAuthCorpApiClient(corpId, companyPermanentCode string, agentId int) error {
	if s.ThirdAppClient == nil {
		return fmt.Errorf("Sdk.ThirdAppClient还未初始化")
	}
	apiClient := apis.NewAuthCorpApiClient(corpId, companyPermanentCode, agentId, s.ThirdAppClient, s.Options)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.ThirdAuthCorpsClient[corpId] = apiClient
	return nil
}

// 第三方应用：获取授权企业客户端
func (s *sdk) GetThirdAuthCorpApiClient(corpId string) (*apis.ApiClient, error) {
	// 从数据库或缓存读取企业数据
	if s.GetThirdAppAuthCorpFunc != nil {
		corp, err := s.GetThirdAppAuthCorpFunc(corpId, s.ThirdAppClient.AppSuiteId)
		if err != nil {
			return nil, err
		} else if corp.PermanentCode != "" {
			if err := s.NewThirdAuthCorpApiClient(corpId, corp.PermanentCode, corp.AgentId); err != nil {
				return nil, err
			}
		}
	}

	s.mutex.RLock()
	if v, ok := s.ThirdAuthCorpsClient[corpId]; ok {
		s.mutex.RUnlock()
		return v, nil
	}
	s.mutex.RUnlock()

	return nil, fmt.Errorf("第三方应用：corpid不存在：%s", corpId)
}

// 第三方应用：移除授权企业，比如企业取消授权时触发
func (s *sdk) RemoveThirdAuthCorp(corpId string) {
	apiClient, err := s.GetThirdAuthCorpApiClient(corpId)
	if err != nil {
		return
	}

	apiClient.RemoveToken()

	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.ThirdAuthCorpsClient, corpId)
}

// 自建应用：授权企业API客户端初始化
func (s *sdk) NewSelfAuthCorpApiClient(corpId, corpSecret string) error {
	apiClient := apis.NewSelfCorpApiClient(corpId, corpSecret, s.Options)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.SelfAuthCorpsClient[corpId] = apiClient
	return nil
}

// 通讯录：API客户端初始化
func (s *sdk) NewUserAuthCorpApiClient(corpId, userSecret string) error {
	apiClient := apis.NewUserCorpApiClient(corpId, userSecret, s.Options)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.UserAuthCorpsClient[corpId] = apiClient
	return nil
}

// 通讯录：设置通讯录回调token和加密key (如果要处理微信回调, 这一步是必须的)
func (s *sdk) NewUserCallbackHandler(corpId, token, encodingAESKey string) error {
	if token == "" || encodingAESKey == "" {
		return fmt.Errorf("传参不能为空")
	}
	callback, err := callbacks.NewCallbackHandler(token, encodingAESKey)
	if err == nil {
		s.UserCallback[corpId] = callback
	}
	return nil
}

// 客服：客服API客户端初始化
func (s *sdk) NewKfAuthCorpApiClient(corpId, kfSecret string) error {
	apiClient := apis.NewKfCorpApiClient(corpId, kfSecret, s.Options)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.KfAuthCorpsClient[corpId] = apiClient
	return nil
}

// 客服：设置客服回调token和加密key (如果要处理微信回调, 这一步是必须的)
func (s *sdk) NewKfCallbackHandler(corpId, token, encodingAESKey string) error {
	if token == "" || encodingAESKey == "" {
		return fmt.Errorf("传参不能为空")
	}
	callback, err := callbacks.NewCallbackHandler(token, encodingAESKey)
	if err == nil {
		s.KfCallback[corpId] = callback
	}
	return nil
}
