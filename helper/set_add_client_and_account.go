package helper

import (
	model_add_client_and_account "jdbbank/cms_middleware_generate_ufx/model/add_client_and_account"
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	"os"
	"strings"
)

func SetAddClientAndAccount(req model_get_info.GET_UFX_INFO_MODEL) (*model_add_client_and_account.UFXMsg, error) {
	var u model_add_client_and_account.UFXMsg
	regId, err := generateUniqueID()
	if err != nil {
		return nil, err

	}
	u.Direction = strings.TrimSpace("Rq")
	u.MsgType = strings.TrimSpace("Application")
	u.Version = strings.TrimSpace("2.0")
	msgId := strings.TrimSpace("JDB_MSGID_" + regId)
	u.MsgId = msgId
	u.Source.App = strings.TrimSpace("Web01")

	// set Application
	regNumber := strings.TrimSpace("JDB_REGNUM_" + regId)
	u.MsgData.Application.RegNumber = regNumber
	u.MsgData.Application.Institution = strings.TrimSpace("0001")
	u.MsgData.Application.OrderDprt = strings.TrimSpace(getStringValue(req.BRANCH_CODE))
	u.MsgData.Application.ObjectType = strings.TrimSpace("Client")
	u.MsgData.Application.ActionType = strings.TrimSpace("AddOrUpdate")

	// set result details tag
	u.MsgData.Application.ResultDtls.Parm.ParmCode = strings.TrimSpace("Response")
	u.MsgData.Application.ResultDtls.Parm.Value = strings.TrimSpace("Y")

	// set client
	u.MsgData.Application.Data.Client.ClientType = strings.TrimSpace("PR")
	// set client info
	u.MsgData.Application.Data.Client.ClientInfo.ClientNumber = strings.TrimSpace(getStringValue(req.CUSTOMER_NO))
	u.MsgData.Application.Data.Client.ClientInfo.RegNumberType = strings.TrimSpace("RP")
	if req.DOCUMENT_REF_NO != nil {
		u.MsgData.Application.Data.Client.ClientInfo.RegNumber = strings.TrimSpace(getStringValue(req.DOCUMENT_REF_NO))
	} else {
		u.MsgData.Application.Data.Client.ClientInfo.RegNumber = strings.TrimSpace(getStringValue(req.PASSPORT_NO))
	}

	// set client info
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
	// 	gender = strings.TrimSpace("Other")
	// }
	// u.MsgData.Application.Data.Client.ClientInfo.Gender = gender

	// set phone list - only create if we have valid phone data
	var phoneList []model_add_client_and_account.Phone

	// Add telephone if both PHONETYPE and TELEPHONE are not null and not empty
	if req.PHONETYPE != nil && req.TELEPHONE != nil &&
		strings.TrimSpace(getStringValue(req.PHONETYPE)) != "" &&
		strings.TrimSpace(getStringValue(req.TELEPHONE)) != "" {
		phone := model_add_client_and_account.Phone{
			PhoneType:   strings.TrimSpace(getStringValue(req.PHONETYPE)),
			PhoneNumber: strings.TrimSpace(getStringValue(req.TELEPHONE)),
		}
		phoneList = append(phoneList, phone)
	}

	// Add mobile if MOBILE_NUMBER is not null and not empty
	if req.MOBILE_NUMBER != nil && strings.TrimSpace(getStringValue(req.MOBILE_NUMBER)) != "" {
		phone := model_add_client_and_account.Phone{
			PhoneType:   strings.TrimSpace("Mobile"),
			PhoneNumber: strings.TrimSpace(getStringValue(req.MOBILE_NUMBER)),
		}
		phoneList = append(phoneList, phone)
	}

	// Only set PhoneList if we have at least one valid phone entry
	if len(phoneList) > 0 {
		u.MsgData.Application.Data.Client.PhoneList.Phone = phoneList
	}
	// If no phone data, PhoneList will be omitted completely from XML due to omitempty tag

	// set base address - only create if we have valid address data
	if req.ADDRESSLINE1 != nil && strings.TrimSpace(getStringValue(req.ADDRESSLINE1)) != "" {
		u.MsgData.Application.Data.Client.BaseAddress.AddressLine1 = strings.TrimSpace(getStringValue(req.ADDRESSLINE1))
	}
	if req.ADDRESSLINE2 != nil && strings.TrimSpace(getStringValue(req.ADDRESSLINE2)) != "" {
		u.MsgData.Application.Data.Client.BaseAddress.AddressLine2 = strings.TrimSpace(getStringValue(req.ADDRESSLINE2))
	}
	if req.ADDRESSLINE3 != nil && strings.TrimSpace(getStringValue(req.ADDRESSLINE3)) != "" {
		u.MsgData.Application.Data.Client.BaseAddress.AddressLine3 = strings.TrimSpace(getStringValue(req.ADDRESSLINE3))
	}
	if req.COUNTRY != nil && strings.TrimSpace(getStringValue(req.COUNTRY)) != "" {
		u.MsgData.Application.Data.Client.BaseAddress.Country = strings.TrimSpace(getStringValue(req.COUNTRY))
	}
	// If no address data, BaseAddress will be omitted completely from XML due to omitempty tag

	// set card product
	if req.ACCOUNT_PRODUCT_ID != nil && os.Getenv("WITH_CARD_PRODUCT") == "Y" {
		u.MsgData.Application.SubApplList.Application.RegNumber = strings.TrimSpace("REGNUM_" + regId + "_01")
		u.MsgData.Application.SubApplList.Application.ObjectType = strings.TrimSpace("Contract")
		u.MsgData.Application.SubApplList.Application.ActionType = strings.TrimSpace("Add")
		u.MsgData.Application.SubApplList.Application.Data.Contract.ContractIDT.CBSNumber = strings.TrimSpace(getStringValue(req.ACCOUNT_NO))
		u.MsgData.Application.SubApplList.Application.Data.Contract.ContractIDT.CBSCode = strings.TrimSpace("JDB")
		u.MsgData.Application.SubApplList.Application.Data.Contract.ContractName = strings.TrimSpace(getStringValue(req.FIRSTNAME) + " " + getStringValue(req.LASTNAME))
		u.MsgData.Application.SubApplList.Application.Data.Contract.Product.ProductCode1 = strings.TrimSpace(getStringValue(req.ACCOUNT_PRODUCT_ID))
	} else {
		u.MsgData.Application.SubApplList.Application.RegNumber = strings.TrimSpace("REGNUM_" + regId + "_01")
		u.MsgData.Application.SubApplList.Application.ObjectType = strings.TrimSpace("Contract")
		u.MsgData.Application.SubApplList.Application.ActionType = strings.TrimSpace("Add")
		u.MsgData.Application.SubApplList.Application.Data.Contract.ContractIDT.CBSNumber = strings.TrimSpace(getStringValue(req.ACCOUNT_NO))
		u.MsgData.Application.SubApplList.Application.Data.Contract.ContractIDT.CBSCode = strings.TrimSpace("JDB")
		u.MsgData.Application.SubApplList.Application.Data.Contract.ContractName = strings.TrimSpace(getStringValue(req.FIRSTNAME) + " " + getStringValue(req.LASTNAME))
		u.MsgData.Application.SubApplList.Application.Data.Contract.Product.ProductCode1 = strings.TrimSpace("001-JDB_DUMMY_ACC_" + getStringValue(req.ACCOUNT_CCY))
	}

	return &u, nil
}
