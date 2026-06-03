package helper

import (
	model_add_account_to_client "jdbbank/cms_middleware_generate_ufx/model/add_account_to_client"
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	"os"
	"strings"
)

func SetAddAccountToClient(req model_get_info.GET_UFX_INFO_MODEL) (*model_add_account_to_client.UFXMsg, error) {
	var u model_add_account_to_client.UFXMsg
	regId, err := generateUniqueID()
	if err != nil {
		return nil, err

	}
	u.Direction = strings.TrimSpace("Rq")
	u.MsgType = strings.TrimSpace("Application")
	u.Version = strings.TrimSpace("2.0")
	u.MsgId = strings.TrimSpace("JDB_MSGID_" + regId)
	u.Source.App = strings.TrimSpace("Web01")

	// set Application
	u.MsgData.Application.RegNumber = strings.TrimSpace("JDB_REGNUM_" + regId)
	u.MsgData.Application.OrderDprt = strings.TrimSpace(getStringValue(req.BRANCH_CODE))
	u.MsgData.Application.ObjectType = strings.TrimSpace("Contract")
	u.MsgData.Application.ActionType = strings.TrimSpace("Add")

	// set client
	u.MsgData.Application.ObjectFor.ClientIDT.ClientInfo.ClientNumber = strings.TrimSpace(getStringValue(req.CUSTOMER_NO))
	if req.SHORT_NAME != nil {
		u.MsgData.Application.ObjectFor.ClientIDT.ClientInfo.ShortName = strings.TrimSpace(getStringValue(req.SHORT_NAME))
	} else {
		u.MsgData.Application.ObjectFor.ClientIDT.ClientInfo.ShortName = strings.TrimSpace(getStringValue(req.CUSTOMER_NO))
	}
	// set contract
	u.MsgData.Application.Data.Contract.ContractIDT.CBSNumber = strings.TrimSpace(getStringValue(req.ACCOUNT_NO))
	u.MsgData.Application.Data.Contract.ContractIDT.CBSCode = strings.TrimSpace("JDB")
	u.MsgData.Application.Data.Contract.CommentText = strings.TrimSpace("Add Account to Client")
	if req.ACCOUNT_PRODUCT_ID != nil && os.Getenv("WITH_CARD_PRODUCT") == "Y" {
		u.MsgData.Application.Data.Contract.ContractName = strings.TrimSpace(getStringValue(req.ACCOUNT_PRODUCT_NAME))
		u.MsgData.Application.Data.Contract.Product.ProductCode1 = strings.TrimSpace(getStringValue(req.ACCOUNT_PRODUCT_ID))
	} else {
		u.MsgData.Application.Data.Contract.ContractName = strings.TrimSpace(getStringValue(req.FIRSTNAME) + " " + getStringValue(req.LASTNAME))
		u.MsgData.Application.Data.Contract.Product.ProductCode1 = strings.TrimSpace("001-JDB_DUMMY_ACC_" + getStringValue(req.ACCOUNT_CCY))
	}

	return &u, nil
}
