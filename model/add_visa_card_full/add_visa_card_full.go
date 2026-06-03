package model_add_visa_card_full

import (
	"encoding/xml"
)

type UFXMsg struct {
	XMLName   xml.Name `xml:"UFXMsg"`
	Direction string   `xml:"direction,attr,omitempty"`
	MsgType   string   `xml:"msg_type,attr,omitempty"`
	Version   string   `xml:"version,attr,omitempty"`
	MsgId     string   `xml:"MsgId,omitempty"`
	Source    Source   `xml:"Source,omitempty"`
	MsgData   MsgData  `xml:"MsgData,omitempty"`
}

type Source struct {
	App string `xml:"app,attr,omitempty"`
}

type MsgData struct {
	Application Application `xml:"Application,omitempty"`
}

type Application struct {
	RegNumber   string               `xml:"RegNumber,omitempty"`
	Institution string               `xml:"Institution,omitempty"`
	OrderDprt   string               `xml:"OrderDprt,omitempty"`
	ObjectType  string               `xml:"ObjectType,omitempty"`
	ActionType  string               `xml:"ActionType,omitempty"`
	ResultDtls  ResultDtls           `xml:"ResultDtls,omitempty"`
	Data        Data                 `xml:"Data,omitempty"`
	SubApplList SubApplListIssueCard `xml:"SubApplList,omitempty"`
}
type SubApplListIssueCard struct {
	ApplicationIssueCard ApplicationIssueCard `xml:"Application,omitempty"`
}

type ResultDtls struct {
	Parm Parm `xml:"Parm,omitempty"`
}

type Parm struct {
	ParmCode string `xml:"ParmCode,omitempty"`
	Value    string `xml:"Value,omitempty"`
}

type Data struct {
	Client Client `xml:"Client,omitempty"`
}

type Client struct {
	ClientType  string      `xml:"ClientType,omitempty"`
	ClientInfo  ClientInfo  `xml:"ClientInfo,omitempty"`
	PhoneList   PhoneList   `xml:"PhoneList,omitempty"`
	BaseAddress BaseAddress `xml:"BaseAddress,omitempty"`
}

type ClientInfo struct {
	ClientNumber  string `xml:"ClientNumber,omitempty"`
	RegNumberType string `xml:"RegNumberType,omitempty"`
	RegNumber     string `xml:"RegNumber,omitempty"`
	ShortName     string `xml:"ShortName,omitempty"`
	Title         string `xml:"Title,omitempty"`
	FirstName     string `xml:"FirstName,omitempty"`
	LastName      string `xml:"LastName,omitempty"`
	SecurityName  string `xml:"SecurityName,omitempty"`
	Citizenship   string `xml:"Citizenship,omitempty"`
	MaritalStatus string `xml:"MaritalStatus,omitempty"`
	Position      string `xml:"Position,omitempty"`
	BirthDate     string `xml:"BirthDate,omitempty"`
	Gender        string `xml:"Gender,omitempty"`
}

type PhoneList struct {
	Phone []Phone `xml:"Phone,omitempty"`
}

// Custom XML marshaling for PhoneList
func (p PhoneList) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if len(p.Phone) == 0 {
		return nil
	}
	type alias PhoneList
	return e.EncodeElement(alias(p), start)
}

type Phone struct {
	PhoneType   string `xml:"PhoneType,omitempty"`
	PhoneNumber string `xml:"PhoneNumber,omitempty"`
}

type BaseAddress struct {
	EMail        string `xml:"EMail,omitempty"`
	Country      string `xml:"Country,omitempty"`
	City         string `xml:"City,omitempty"`
	PostalCode   string `xml:"PostalCode,omitempty"`
	AddressLine1 string `xml:"AddressLine1,omitempty"`
	AddressLine2 string `xml:"AddressLine2,omitempty"`
	AddressLine3 string `xml:"AddressLine3,omitempty"`
}

func (b BaseAddress) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	// Check if all fields are empty
	if b.EMail == "" && b.Country == "" && b.City == "" &&
		b.PostalCode == "" && b.AddressLine1 == "" &&
		b.AddressLine2 == "" && b.AddressLine3 == "" {
		return nil // Omit the <BaseAddress> tag
	}

	type alias BaseAddress
	return e.EncodeElement(alias(b), start)
}

type ApplicationIssueCard struct {
	RegNumberIssueCard  string                `xml:"RegNumber,omitempty"`
	ObjectTypeIssueCard string                `xml:"ObjectType,omitempty"`
	ActionTypeIssueCard string                `xml:"ActionType,omitempty"`
	DataIssueCard       DataContractIssueCard `xml:"Data,omitempty"`
	SubApplListCard     SubApplListCard       `xml:"SubApplList,omitempty"`
}
type SubApplListCard struct {
	ApplicationCard ApplicationCard `xml:"Application,omitempty"`
}
type ApplicationCard struct {
	RegNumberCard  string           `xml:"RegNumber,omitempty"`
	ObjectTypeCard string           `xml:"ObjectType,omitempty"`
	ActionTypeCard string           `xml:"ActionType,omitempty"`
	DataCard       DataContractCard `xml:"Data,omitempty"`
}
type DataContractIssueCard struct {
	ContractIssueCard ContractIssueCard `xml:"Contract,omitempty"`
}
type DataContractCard struct {
	ContractCard ContractCard `xml:"Contract,omitempty"`
}

type ContractIssueCard struct {
	ContractIDT  ContractIDT `xml:"ContractIDT,omitempty"`
	ContractName string      `xml:"ContractName,omitempty"`
	Product      Product     `xml:"Product,omitempty"`
}
type ContractCard struct {
	ContractName    string          `xml:"ContractName,omitempty"`
	Product         Product         `xml:"Product,omitempty"`
	PlasticInfo     PlasticInfo     `xml:"PlasticInfo,omitempty"`
	AddContractInfo AddContractInfo `xml:"AddContractInfo,omitempty"`
}

type ContractIDT struct {
	CBSNumber string `xml:"CBSNumber,omitempty"`
	CBSCode   string `xml:"CBSCode,omitempty"`
}

type Product struct {
	ProductCode1 string `xml:"ProductCode1,omitempty"`
}

type PlasticInfo struct {
	FirstName string `xml:"FirstName,omitempty"`
	LastName  string `xml:"LastName,omitempty"`
}

type AddContractInfo struct {
	ADDINFO01 string `xml:"ADDINFO01,omitempty"`
}

// Add a method to check if SubApplListCard should be included
func (a ApplicationIssueCard) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	type Alias ApplicationIssueCard
	if (a.SubApplListCard == SubApplListCard{}) { // Check if the field is empty
		return e.EncodeElement(struct {
			Alias
			SubApplListCard *SubApplListCard `xml:"SubApplList,omitempty"` // Use nil pointer to omit
		}{Alias: Alias(a), SubApplListCard: nil}, start)
	}
	return e.EncodeElement(struct {
		Alias
	}{Alias: Alias(a)}, start)
}
