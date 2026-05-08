package daoutils

import (
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/common"
)

func ParseStatusWhere(status, statusWhere string) string {
	if statusWhere == "" {
		statusWhere = common.StatusWhereEnable
	}
	where := ""
	switch statusWhere {
	case common.StatusWhereEnable:
		where = fmt.Sprintf(" and %s = %v", status, common.SYS_STATUS_1)
	case common.StatusWhereDisable:
		where = fmt.Sprintf(" and %s = %v", status, common.SYS_STATUS_0)
	case common.StatusWhereUnable:
		where = fmt.Sprintf(" and %s = %v", status, common.SYS_STATUS_2)
	case common.StatusWhereAll:
		where = fmt.Sprintf(" and %s >=0", status)
	}
	return where
}
