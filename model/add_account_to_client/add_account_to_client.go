package model_add_account_to_client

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
	RegNumber  string    `xml:"RegNumber,omitempty"`
	OrderDprt  string    `xml:"OrderDprt,omitempty"`
	ObjectType string    `xml:"ObjectType,omitempty"`
	ActionType string    `xml:"ActionType,omitempty"`
	ObjectFor  ObjectFor `xml:"ObjectFor,omitempty"`
	Data       Data      `xml:"Data,omitempty"`
}

type ObjectFor struct {
	ClientIDT ClientIDT `xml:"ClientIDT,omitempty"`
}

type ClientIDT struct {
	ClientInfo ClientInfo `xml:"ClientInfo,omitempty"`
}

type ClientInfo struct {
	ClientNumber string `xml:"ClientNumber,omitempty"`
	ShortName    string `xml:"ShortName,omitempty"`
	RegNumber    string `xml:"RegNumber,omitempty"`
}

type Data struct {
	Contract Contract `xml:"Contract,omitempty"`
}

type Contract struct {
	ContractIDT  ContractIDT `xml:"ContractIDT,omitempty"`
	ContractName string      `xml:"ContractName,omitempty"`
	CommentText  string      `xml:"CommentText,omitempty"`
	Product      Product     `xml:"Product,omitempty"`
}

type ContractIDT struct {
	CBSNumber string `xml:"CBSNumber,omitempty"`
	CBSCode   string `xml:"CBSCode,omitempty"`
}

type Product struct {
	ProductCode1 string `xml:"ProductCode1,omitempty"`
}
