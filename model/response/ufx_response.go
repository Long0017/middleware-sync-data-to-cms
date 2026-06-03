package model_response

import "encoding/xml"

type SendFileResponse struct {
	XMLName   xml.Name `xml:"UFXMsg"`
	Direction string   `xml:"direction,attr"`
	MsgType   string   `xml:"msg_type,attr"`
	Version   string   `xml:"version,attr"`
	RespClass string   `xml:"resp_class,attr"`
	RespCode  string   `xml:"resp_code,attr"`
	RespText  string   `xml:"resp_text,attr"`
	MsgId     string   `xml:"MsgId"`
	Source    struct {
		App string `xml:"app,attr"`
	} `xml:"Source"`
	MsgData struct {
		Application struct {
			RegNumber  string `xml:"RegNumber"`
			OrderDprt  string `xml:"OrderDprt"`
			ObjectType string `xml:"ObjectType"`
			ActionType string `xml:"ActionType"`
			Data       struct {
				Client struct {
					ClientType string `xml:"ClientType"`
					ClientInfo struct {
						ClientNumber  string `xml:"ClientNumber"`
						RegNumberType string `xml:"RegNumberType"`
						RegNumber     string `xml:"RegNumber"`
						FirstName     string `xml:"FirstName"`
						LastName      string `xml:"LastName"`
						BirthDate     string `xml:"BirthDate"`
					} `xml:"ClientInfo"`
					PlasticInfo string `xml:"PlasticInfo"`
					PhoneList   struct {
						Phone struct {
							PhoneType   string `xml:"PhoneType"`
							PhoneNumber string `xml:"PhoneNumber"`
						} `xml:"Phone"`
					} `xml:"PhoneList"`
					DateOpen string `xml:"DateOpen"`
					AddInfo  struct {
						ADDINFO01 string `xml:"ADDINFO01"`
						ADDINFO02 string `xml:"ADDINFO02"`
						ADDINFO03 string `xml:"ADDINFO03"`
						ADDINFO04 string `xml:"ADDINFO04"`
					} `xml:"AddInfo"`
				} `xml:"Client"`
			} `xml:"Data"`
			Status struct {
				RespClass     string `xml:"RespClass"`
				RespCode      string `xml:"RespCode"`
				RespText      string `xml:"RespText"`
				PostingStatus string `xml:"PostingStatus"`
			} `xml:"Status"`
		} `xml:"Application"`
	} `xml:"MsgData"`
}
