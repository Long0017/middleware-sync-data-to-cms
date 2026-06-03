package helper

import (
	"fmt"
	model_add_visa_card_full "jdbbank/cms_middleware_generate_ufx/model/add_visa_card_full"
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	"log"
	"os"
	"strings"
)

func SetAddVisaCardFull(req model_get_info.GET_UFX_INFO_MODEL) (*model_add_visa_card_full.UFXMsg, error) {
	log.Println("Setting Add Visa Card Full UFX Message")
	var u model_add_visa_card_full.UFXMsg
	regId, err := generateUniqueID()
	if err != nil {
		return nil, err

	}
	u.Direction = strings.TrimSpace("Rq")
	u.MsgType = strings.TrimSpace("Application")
	u.Version = strings.TrimSpace("2.0")
	msgId := strings.TrimSpace(fmt.Sprintf("JDB_MSGID_%s", regId))
	u.MsgId = msgId
	u.Source.App = strings.TrimSpace("Web01")

	// set Application
	regNumber := strings.TrimSpace(fmt.Sprintf("REGNUM_%s_01", regId))
	u.MsgData.Application.RegNumber = regNumber
	u.MsgData.Application.Institution = strings.TrimSpace("0001")
	u.MsgData.Application.OrderDprt = strings.TrimSpace(getStringValue(req.BRANCH_CODE))
	u.MsgData.Application.ObjectType = strings.TrimSpace("Client")
	u.MsgData.Application.ActionType = strings.TrimSpace("Add")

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

	// u.MsgData.Application.Data.Client.ClientInfo.ShortName = strings.TrimSpace(getStringValue(req.SHORT_NAME))
	if req.SHORT_NAME != nil {
		u.MsgData.Application.Data.Client.ClientInfo.ShortName = strings.TrimSpace(getStringValue(req.SHORT_NAME))
	} else {
		u.MsgData.Application.Data.Client.ClientInfo.ShortName = strings.TrimSpace(getStringValue(req.CUSTOMER_NO))
	}
	// u.MsgData.Application.Data.Client.ClientInfo.Title = strings.TrimSpace(getStringValue(req.TITLE))
	u.MsgData.Application.Data.Client.ClientInfo.FirstName = strings.TrimSpace(getStringValue(req.FIRSTNAME))
	u.MsgData.Application.Data.Client.ClientInfo.LastName = strings.TrimSpace(getStringValue(req.LASTNAME))
	u.MsgData.Application.Data.Client.ClientInfo.SecurityName = strings.TrimSpace(getStringValue(req.SECURITYNAME))
	u.MsgData.Application.Data.Client.ClientInfo.Citizenship = strings.TrimSpace(getStringValue(req.COUNTRY))
	u.MsgData.Application.Data.Client.ClientInfo.MaritalStatus = strings.TrimSpace(getStringValue(req.MARITALSTATUS))
	u.MsgData.Application.Data.Client.ClientInfo.Position = strings.TrimSpace(getStringValue(req.POSITION))
	u.MsgData.Application.Data.Client.ClientInfo.BirthDate = strings.TrimSpace(getFormattedDate(req.BIRTHDATE))

	// genderMap := map[string]string{"M": "Male", "F": "Female"}
	// gender := strings.TrimSpace(genderMap[getStringValue(req.GENDER)])
	// if gender == "" {
	// 	gender = strings.TrimSpace("Other")
	// }
	// u.MsgData.Application.Data.Client.ClientInfo.Gender = gender

	// set phone list
	setPhoneList(req, &u.MsgData.Application.Data.Client.PhoneList)

	// set base address - only create if we have valid address data
	hasValidAddress := false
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
	if req.COUNTRY != nil && strings.TrimSpace(getStringValue(req.COUNTRY)) != "" {
		u.MsgData.Application.Data.Client.BaseAddress.Country = strings.TrimSpace(getStringValue(req.COUNTRY))
		hasValidAddress = true
	}

	// If no valid address data, set empty BaseAddress to be omitted from XML
	if !hasValidAddress {
		u.MsgData.Application.Data.Client.BaseAddress = model_add_visa_card_full.BaseAddress{}
	}

	// set card product
	u.MsgData.Application.SubApplList.ApplicationIssueCard.RegNumberIssueCard = strings.TrimSpace(fmt.Sprintf("REGNUM_%s_02", regId))
	u.MsgData.Application.SubApplList.ApplicationIssueCard.ObjectTypeIssueCard = strings.TrimSpace("Contract")
	u.MsgData.Application.SubApplList.ApplicationIssueCard.ActionTypeIssueCard = strings.TrimSpace("Add")
	u.MsgData.Application.SubApplList.ApplicationIssueCard.DataIssueCard.ContractIssueCard.ContractIDT.CBSNumber = strings.TrimSpace(getStringValue(req.ACCOUNT_NO))
	u.MsgData.Application.SubApplList.ApplicationIssueCard.DataIssueCard.ContractIssueCard.ContractIDT.CBSCode = strings.TrimSpace("JDB")
	if req.ACCOUNT_PRODUCT_ID != nil && os.Getenv("WITH_CARD_PRODUCT") == "Y" {
		log.Println("Setting with card product")
		u.MsgData.Application.SubApplList.ApplicationIssueCard.DataIssueCard.ContractIssueCard.ContractName = strings.TrimSpace(getStringValue(req.FIRSTNAME) + " " + getStringValue(req.LASTNAME))
		u.MsgData.Application.SubApplList.ApplicationIssueCard.DataIssueCard.ContractIssueCard.Product.ProductCode1 = strings.TrimSpace(getStringValue(req.ACCOUNT_PRODUCT_ID))

		if req.CARD_PRODUCT_ID != nil {
			u.MsgData.Application.SubApplList.ApplicationIssueCard.SubApplListCard.ApplicationCard.RegNumberCard = strings.TrimSpace(fmt.Sprintf("REGNUM_%s_03", regId))
			u.MsgData.Application.SubApplList.ApplicationIssueCard.SubApplListCard.ApplicationCard.ObjectTypeCard = strings.TrimSpace("Contract")
			u.MsgData.Application.SubApplList.ApplicationIssueCard.SubApplListCard.ApplicationCard.ActionTypeCard = strings.TrimSpace("Add")
			u.MsgData.Application.SubApplList.ApplicationIssueCard.SubApplListCard.ApplicationCard.DataCard.ContractCard.ContractName = strings.TrimSpace(getStringValue(req.FIRSTNAME) + " " + getStringValue(req.LASTNAME))
			u.MsgData.Application.SubApplList.ApplicationIssueCard.SubApplListCard.ApplicationCard.DataCard.ContractCard.Product.ProductCode1 = strings.TrimSpace(getStringValue(req.CARD_PRODUCT_ID))
		}

		// Set plastic info only if we have valid card name data
		if (req.CARD_FNAME != nil && strings.TrimSpace(getStringValue(req.CARD_FNAME)) != "") ||
			(req.CARD_LNAME != nil && strings.TrimSpace(getStringValue(req.CARD_LNAME)) != "") {
			setPlasticInfo(req, &u.MsgData.Application.SubApplList.ApplicationIssueCard.SubApplListCard.ApplicationCard.DataCard.ContractCard.PlasticInfo)
		}

	} else {
		log.Println("Setting with dummy card product")
		u.MsgData.Application.SubApplList.ApplicationIssueCard.DataIssueCard.ContractIssueCard.ContractName = strings.TrimSpace(getStringValue(req.FIRSTNAME) + " " + getStringValue(req.LASTNAME))
		u.MsgData.Application.SubApplList.ApplicationIssueCard.DataIssueCard.ContractIssueCard.Product.ProductCode1 = strings.TrimSpace("001-JDB_DUMMY_ACC_" + getStringValue(req.ACCOUNT_CCY))
		u.MsgData.Application.SubApplList.ApplicationIssueCard.SubApplListCard = model_add_visa_card_full.SubApplListCard{}
	}

	return &u, nil
}

func setPhoneList(req model_get_info.GET_UFX_INFO_MODEL, phoneList *model_add_visa_card_full.PhoneList) {
	var phones []model_add_visa_card_full.Phone

	// Add telephone if both PHONETYPE and TELEPHONE are not null and not empty
	if req.PHONETYPE != nil && req.TELEPHONE != nil &&
		strings.TrimSpace(getStringValue(req.PHONETYPE)) != "" &&
		strings.TrimSpace(getStringValue(req.TELEPHONE)) != "" {
		phones = append(phones, model_add_visa_card_full.Phone{
			PhoneType:   strings.TrimSpace(getStringValue(req.PHONETYPE)),
			PhoneNumber: strings.TrimSpace(getStringValue(req.TELEPHONE)),
		})
	}

	// Add mobile if MOBILE_NUMBER is not null and not empty
	if req.MOBILE_NUMBER != nil && strings.TrimSpace(getStringValue(req.MOBILE_NUMBER)) != "" {
		phones = append(phones, model_add_visa_card_full.Phone{
			PhoneType:   strings.TrimSpace("Mobile"),
			PhoneNumber: strings.TrimSpace(getStringValue(req.MOBILE_NUMBER)),
		})
	}

	// Only set PhoneList if we have at least one valid phone entry
	if len(phones) > 0 {
		phoneList.Phone = phones
	}
	// If no phone data, PhoneList will be omitted completely from XML due to omitempty tag
}

func setPlasticInfo(req model_get_info.GET_UFX_INFO_MODEL, info *model_add_visa_card_full.PlasticInfo) {
	// Only set plastic info if we have valid card name data
	if req.CARD_FNAME != nil && strings.TrimSpace(getStringValue(req.CARD_FNAME)) != "" {
		info.FirstName = strings.TrimSpace(getStringValue(req.CARD_FNAME))
	}
	if req.CARD_LNAME != nil && strings.TrimSpace(getStringValue(req.CARD_LNAME)) != "" {
		info.LastName = strings.TrimSpace(getStringValue(req.CARD_LNAME))
	}
}
