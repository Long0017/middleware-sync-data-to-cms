package model_update_shortname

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

type Data struct {
	Client Client `xml:"Client,omitempty"`
}

type Client struct {
	ClientType string     `xml:"ClientType,omitempty"`
	ClientInfo ClientInfo `xml:"ClientInfo,omitempty"`
}

type ClientInfo struct {
	ClientNumber  string `xml:"ClientNumber,omitempty"`
	RegNumberType string `xml:"RegNumberType,omitempty"`
	RegNumber     string `xml:"RegNumber,omitempty"`
	ShortName     string `xml:"ShortName,omitempty"`
}
