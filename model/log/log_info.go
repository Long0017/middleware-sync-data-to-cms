package model_log

type LogInfo struct {
	RequestId        string      `json:"requestId"`
	ServiceName      string      `json:"serviceName"`
	FunctionName     string      `json:"functionName"`
	TransTitle       string      `json:"transTitle"`
	TransStatus      string      `json:"transStatus"`
	TransCode        string      `json:"transCode"`
	TransMessage     string      `json:"transMessage"`
	TransDescription string      `json:"transDescription"`
	Data             interface{} `json:"data"`
	TransDate        string      `json:"transDate"`
	TransTime        string      `json:"transTime"`
}
