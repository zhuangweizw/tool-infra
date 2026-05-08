package apis
import (
	"encoding/json"
	"net/url"
)
type ReqDeleteUser struct {
	UserId         string   `json:"userid"`
}

type ResDeleteUser struct {
	CommonResp
}

var _ urlValuer = ReqDeleteUser{}

func (x ReqDeleteUser) intoURLValues() url.Values {
	var vals map[string]interface{}
	jsonBytes, _ := json.Marshal(x)
	_ = json.Unmarshal(jsonBytes, &vals)

	var ret url.Values = make(map[string][]string)
	for k, v := range vals {
		ret.Add(k, StrVal(v))
	}
	return ret
}

var _ bodyer = ResDeleteUser{}

func (x ResDeleteUser) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecDeleteUser(req ReqDeleteUser) (ResDeleteUser, error) {
	var resp ResDeleteUser
	err := c.executeWXApiGet("/cgi-bin/user/delete", req, &resp, true)
	if err != nil {
		return ResDeleteUser{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResDeleteUser{}, bizErr
	}
	return resp, nil
}
