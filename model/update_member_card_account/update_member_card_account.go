package model_update_member_card_account

import "encoding/xml"

type UFXMsg struct {
	XMLName   xml.Name `xml:"UFXMsg"`
	Scheme    string   `xml:"scheme,attr"`
	MsgType   string   `xml:"msg_type,attr"`
	Version   string   `xml:"version,attr"`
	Direction string   `xml:"direction,attr"`
	MsgId     string   `xml:"MsgId,omitempty"`
	Source    Source   `xml:"Source"`
	MsgData   MsgData  `xml:"MsgData"`
}

type Source struct {
	App string `xml:"app,attr"`
}

type MsgData struct {
	Application Application `xml:"Application,omitempty"`
}

type Application struct {
	RegNumber   string    `xml:"RegNumber,omitempty"`
	Institution string    `xml:"Institution,omitempty"`
	OrderDprt   string    `xml:"OrderDprt,omitempty"`
	ObjectType  string    `xml:"ObjectType,omitempty"`
	ActionType  string    `xml:"ActionType,omitempty"`
	ObjectFor   ObjectFor `xml:"ObjectFor,omitempty"`
	Data        Data      `xml:"Data,omitempty"`
}

type ObjectFor struct {
	ContractIDT ContractIDT `xml:"ContractIDT,omitempty"`
}

type ContractIDT struct {
	CBSNumber string `xml:"CBSNumber,omitempty"`
	CBSCode   string `xml:"CBSCode,omitempty"`
	Client    Client `xml:"Client,omitempty"`
}

type Client struct {
	ClientInfo ClientInfo `xml:"ClientInfo,omitempty"`
}

type ClientInfo struct {
	ClientNumber string `xml:"ClientNumber,omitempty"`
}

type Data struct {
	Contract Contract `xml:"Contract,omitempty"`
}

type Contract struct {
	ContractIDT DataContractIDT `xml:"ContractIDT,omitempty"`
}

type DataContractIDT struct {
	CBSNumber string `xml:"CBSNumber,omitempty"`
	CBSCode   string `xml:"CBSCode,omitempty"`
}
