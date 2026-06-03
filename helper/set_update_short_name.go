package helper

import (
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	model_update_shortname "jdbbank/cms_middleware_generate_ufx/model/update_short_name"
	"strings"
)

func SetUpdateShortName(req model_get_info.GET_UFX_INFO_MODEL) (*model_update_shortname.UFXMsg, error) {
	var u model_update_shortname.UFXMsg

	regId, err := generateUniqueID()
	if err != nil {
		return nil, err
	}

	u.Direction = strings.TrimSpace("Rq")
	u.MsgType = strings.TrimSpace("Application")
	u.Version = strings.TrimSpace("2.4")
	u.MsgId = strings.TrimSpace("JDB_MSGID_" + regId)
	u.Source.App = strings.TrimSpace("Web01")

	// set Application
	u.MsgData.Application.RegNumber = strings.TrimSpace("JDB_REGNUM_" + regId)
	u.MsgData.Application.Institution = strings.TrimSpace("0001")
	u.MsgData.Application.OrderDprt = strings.TrimSpace(getStringValue(req.BRANCH_CODE))
	u.MsgData.Application.ObjectType = strings.TrimSpace("Client")
	u.MsgData.Application.ActionType = strings.TrimSpace("Update")

	// set result details tag
	u.MsgData.Application.ResultDtls.Parm.ParmCode = strings.TrimSpace("Response")
	u.MsgData.Application.ResultDtls.Parm.Value = strings.TrimSpace("Y")

	// set ObjectFor - target client to update
	u.MsgData.Application.ObjectFor.ClientIDT.ClientInfo.ClientNumber = strings.TrimSpace(getStringValue(req.CUSTOMER_NO))
	u.MsgData.Application.ObjectFor.ClientIDT.ClientInfo.ShortName = strings.TrimSpace("<<<NONE>>>")

	// set Data - new client information
	u.MsgData.Application.Data.Client.ClientType = strings.TrimSpace("PR")
	u.MsgData.Application.Data.Client.ClientInfo.RegNumberType = strings.TrimSpace("RP")

	// Set document number priority
	if req.DOCUMENT_REF_NO != nil {
		u.MsgData.Application.Data.Client.ClientInfo.RegNumber = strings.TrimSpace(getStringValue(req.DOCUMENT_REF_NO))
	} else {
		u.MsgData.Application.Data.Client.ClientInfo.RegNumber = strings.TrimSpace(getStringValue(req.PASSPORT_NO))
	}
	// Set new short name - this is the main field being updated
	if req.SHORT_NAME != nil && strings.TrimSpace(getStringValue(req.SHORT_NAME)) != "" {
		u.MsgData.Application.Data.Client.ClientInfo.ShortName = strings.TrimSpace(getStringValue(req.SHORT_NAME))
	} else {
		// Fallback to customer number if no short name provided
		u.MsgData.Application.Data.Client.ClientInfo.ShortName = strings.TrimSpace(getStringValue(req.CUSTOMER_NO))
	}

	return &u, nil
}
