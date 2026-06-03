package helper

import (
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	model_update_member_card_account "jdbbank/cms_middleware_generate_ufx/model/update_member_card_account"
	"strings"
)

func SetUpdateMemberCardAccount(req model_get_info.GET_UFX_INFO_MODEL) (*model_update_member_card_account.UFXMsg, error) {
	var u model_update_member_card_account.UFXMsg
	regId, err := generateUniqueID()
	if err != nil {
		return nil, err

	}
	u.Scheme = strings.TrimSpace("WAY4Appl")
	u.Direction = strings.TrimSpace("Rq")
	u.MsgType = strings.TrimSpace("Application")
	u.Version = strings.TrimSpace("2.0")
	u.MsgId = strings.TrimSpace("JDB_MSGID_" + regId)
	u.Source.App = strings.TrimSpace("Web")

	// set Application
	u.MsgData.Application.RegNumber = strings.TrimSpace("JDB_REGNUM_" + regId)
	u.MsgData.Application.Institution = strings.TrimSpace("0001")
	u.MsgData.Application.OrderDprt = strings.TrimSpace(getStringValue(req.BRANCH_CODE))
	u.MsgData.Application.ObjectType = strings.TrimSpace("Contract")
	u.MsgData.Application.ActionType = strings.TrimSpace("Update")

	// set client
	u.MsgData.Application.ObjectFor.ContractIDT.CBSNumber = strings.TrimSpace(getStringValue(req.CUSTOMER_NO))
	u.MsgData.Application.ObjectFor.ContractIDT.CBSCode = strings.TrimSpace("JDB")
	u.MsgData.Application.ObjectFor.ContractIDT.Client.ClientInfo.ClientNumber = strings.TrimSpace(getStringValue(req.CUSTOMER_NO))
	// set contract
	u.MsgData.Application.Data.Contract.ContractIDT.CBSNumber = strings.TrimSpace(getStringValue(req.ACCOUNT_NO))
	u.MsgData.Application.Data.Contract.ContractIDT.CBSCode = strings.TrimSpace("JDB")

	return &u, nil
}
