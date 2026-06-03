package helper

import (
	model_client_add_or_update "jdbbank/cms_middleware_generate_ufx/model/client_add_or_update"
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	"strings"
)

func SetClientAddOrUpdate(req model_get_info.GET_UFX_INFO_MODEL) (*model_client_add_or_update.UFXMsg, error) {
	var u model_client_add_or_update.UFXMsg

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
	u.MsgData.Application.Institution = strings.TrimSpace("0001")
	u.MsgData.Application.OrderDprt = strings.TrimSpace(getStringValue(req.BRANCH_CODE))
	u.MsgData.Application.ObjectType = strings.TrimSpace("Client")
	// u.MsgData.Application.ActionType = strings.TrimSpace("AddOrUpdate") // -- old
	u.MsgData.Application.ActionType = strings.TrimSpace("Update") // -- new

	// set result details tag
	u.MsgData.Application.ResultDtls.Parm.ParmCode = strings.TrimSpace("Response")
	u.MsgData.Application.ResultDtls.Parm.Value = strings.TrimSpace("Y")

	// set ObjectFor - target client to update
	u.MsgData.Application.ObjectFor.ClientIDT.ClientInfo.ClientNumber = strings.TrimSpace(getStringValue(req.CUSTOMER_NO))
	u.MsgData.Application.ObjectFor.ClientIDT.ClientInfo.ShortName = strings.TrimSpace("<<<NONE>>>")

	// set client info
	u.MsgData.Application.Data.Client.ClientType = strings.TrimSpace("PR")
	u.MsgData.Application.Data.Client.ClientInfo.ClientNumber = strings.TrimSpace(getStringValue(req.CUSTOMER_NO))
	u.MsgData.Application.Data.Client.ClientInfo.RegNumberType = strings.TrimSpace("RP")
	if req.DOCUMENT_REF_NO != nil {
		u.MsgData.Application.Data.Client.ClientInfo.RegNumber = strings.TrimSpace(getStringValue(req.DOCUMENT_REF_NO))
	} else {
		u.MsgData.Application.Data.Client.ClientInfo.RegNumber = strings.TrimSpace(getStringValue(req.PASSPORT_NO))
	}
	u.MsgData.Application.Data.Client.ClientInfo.RegNumberDetails = strings.TrimSpace(getFormattedDate(req.EXP_SUB_DATE))
	u.MsgData.Application.Data.Client.ClientInfo.ShortName = strings.TrimSpace(getStringValue(req.SHORT_NAME))
	// u.MsgData.Application.Data.Client.ClientInfo.Title = strings.TrimSpace(getStringValue(req.TITLE))
	u.MsgData.Application.Data.Client.ClientInfo.FirstName = strings.TrimSpace(getStringValue(req.FIRSTNAME))
	u.MsgData.Application.Data.Client.ClientInfo.LastName = strings.TrimSpace(getStringValue(req.LASTNAME))
	u.MsgData.Application.Data.Client.ClientInfo.SecurityName = strings.TrimSpace(getStringValue(req.SECURITYNAME))
	u.MsgData.Application.Data.Client.ClientInfo.Citizenship = strings.TrimSpace(getStringValue(req.COUNTRY))
	u.MsgData.Application.Data.Client.ClientInfo.MaritalStatus = strings.TrimSpace(getStringValue(req.MARITALSTATUS))
	u.MsgData.Application.Data.Client.ClientInfo.Position = strings.TrimSpace(getStringValue(req.POSITION))
	u.MsgData.Application.Data.Client.ClientInfo.BirthDate = strings.TrimSpace(getFormattedDate(req.BIRTHDATE))
	// check gender if M = Male else F=Female else O = Other
	// genderMap := map[string]string{"M": "Male", "F": "Female"}
	// gender := strings.TrimSpace(genderMap[getStringValue(req.GENDER)])
	// if gender == "" {
	// 	gender = "Other"
	// }
	// u.MsgData.Application.Data.Client.ClientInfo.Gender = strings.TrimSpace(gender)

	// set phone list - only create if we have valid phone data
	var phoneList []model_client_add_or_update.Phone

	// Add telephone if both PHONETYPE and TELEPHONE are not null and not empty
	if req.PHONETYPE != nil && req.TELEPHONE != nil &&
		strings.TrimSpace(getStringValue(req.PHONETYPE)) != "" &&
		strings.TrimSpace(getStringValue(req.TELEPHONE)) != "" {
		phone := model_client_add_or_update.Phone{
			PhoneType:   strings.TrimSpace(getStringValue(req.PHONETYPE)),
			PhoneNumber: strings.TrimSpace(getStringValue(req.TELEPHONE)),
		}
		phoneList = append(phoneList, phone)
	}

	// Add mobile if MOBILE_NUMBER is not null and not empty
	if req.MOBILE_NUMBER != nil && strings.TrimSpace(getStringValue(req.MOBILE_NUMBER)) != "" {
		phone := model_client_add_or_update.Phone{
			PhoneType:   strings.TrimSpace("Mobile"),
			PhoneNumber: strings.TrimSpace(getStringValue(req.MOBILE_NUMBER)),
		}
		phoneList = append(phoneList, phone)
	}

	// Only set PhoneList if we have at least one valid phone entry
	if len(phoneList) > 0 {
		u.MsgData.Application.Data.Client.PhoneList.Phone = phoneList
	}
	// Note: If no phone data, we leave PhoneList uninitialized so omitempty works

	// set base address - only create if we have valid address data
	hasValidAddress := false
	if req.COUNTRY != nil && strings.TrimSpace(getStringValue(req.COUNTRY)) != "" {
		u.MsgData.Application.Data.Client.BaseAddress.Country = strings.TrimSpace(getStringValue(req.COUNTRY))
		hasValidAddress = true
	}
	if req.ADDRESSLINE1 != nil && strings.TrimSpace(getStringValue(req.ADDRESSLINE1)) != "" {
		u.MsgData.Application.Data.Client.BaseAddress.AddressLine1 = strings.TrimSpace(getStringValue(req.ADDRESSLINE1))
		hasValidAddress = true
	}
	if req.ADDRESSLINE2 != nil && strings.TrimSpace(getStringValue(req.ADDRESSLINE2)) != "" {
		u.MsgData.Application.Data.Client.BaseAddress.AddressLine2 = strings.TrimSpace(getStringValue(req.ADDRESSLINE2))
		hasValidAddress = true
	}
	if req.ADDRESSLINE3 != nil && strings.TrimSpace(getStringValue(req.ADDRESSLINE3)) != "" {
		u.MsgData.Application.Data.Client.BaseAddress.AddressLine3 = strings.TrimSpace(getStringValue(req.ADDRESSLINE3))
		hasValidAddress = true
	}

	// If no valid address data, set empty BaseAddress
	if !hasValidAddress {
		u.MsgData.Application.Data.Client.BaseAddress = model_client_add_or_update.BaseAddress{}
	}

	return &u, nil
}
