package model_client_add_or_update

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
	RegNumber   string     `xml:"RegNumber,omitempty"`
	Institution string     `xml:"Institution,omitempty"`
	OrderDprt   string     `xml:"OrderDprt,omitempty"`
	ObjectType  string     `xml:"ObjectType,omitempty"`
	ActionType  string     `xml:"ActionType,omitempty"`
	ResultDtls  ResultDtls `xml:"ResultDtls,omitempty"`
	ObjectFor   ObjectFor  `xml:"ObjectFor,omitempty"`
	Data        Data       `xml:"Data,omitempty"`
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

/* begin add new struct */
type ObjectFor struct {
	ClientIDT ClientIDT `xml:"ClientIDT,omitempty"`
}

type ClientIDT struct {
	ClientInfo ClientInfoIDT `xml:"ClientInfo,omitempty"`
}

type ClientInfoIDT struct {
	ClientNumber string `xml:"ClientNumber,omitempty"`
	ShortName    string `xml:"ShortName,omitempty"`
}

/* end add new struct */

type Client struct {
	ClientType  string      `xml:"ClientType,omitempty"`
	ClientInfo  ClientInfo  `xml:"ClientInfo,omitempty"`
	PhoneList   PhoneList   `xml:"PhoneList,omitempty"`
	BaseAddress BaseAddress `xml:"BaseAddress,omitempty"`
}

type ClientInfo struct {
	ClientNumber     string `xml:"ClientNumber,omitempty"`
	RegNumberType    string `xml:"RegNumberType,omitempty"`
	RegNumber        string `xml:"RegNumber,omitempty"`
	RegNumberDetails string `xml:"RegNumberDetails,omitempty"`
	ShortName        string `xml:"ShortName,omitempty"`
	Title            string `xml:"Title,omitempty"`
	FirstName        string `xml:"FirstName,omitempty"`
	LastName         string `xml:"LastName,omitempty"`
	MiddleName       string `xml:"MiddleName,omitempty"`
	SecurityName     string `xml:"SecurityName,omitempty"`
	Citizenship      string `xml:"Citizenship,omitempty"`
	MaritalStatus    string `xml:"MaritalStatus,omitempty"`
	Position         string `xml:"Position,omitempty"`
	BirthDate        string `xml:"BirthDate,omitempty"`
	BirthName        string `xml:"BirthName,omitempty"`
	Gender           string `xml:"Gender,omitempty"`
}

type PhoneList struct {
	Phone []Phone `xml:"Phone,omitempty"`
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
