package util

import (
	"bytes"
	"database/sql"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"time"

	"jdbbank/cms_middleware_generate_ufx/helper"
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	model_log "jdbbank/cms_middleware_generate_ufx/model/log"
	model_response "jdbbank/cms_middleware_generate_ufx/model/response"
	"jdbbank/cms_middleware_generate_ufx/repository"
)

var (
	way4CircuitBreaker = NewCircuitBreaker(25, 90*time.Second) // ลด threshold และ timeout

	// ใช้ HTTP client pool แทน single client
	way4HttpClientPool = GetHTTPClientPool()
)

func GenerateUFXFile(db *sql.DB, req model_get_info.GET_UFX_INFO_MODEL, stt string) error {
	start := time.Now()
	AppMetrics.IncrementProcessed()
	PerfMonitor.RecordRequest()

	// ใช้ circuit breaker
	err := way4CircuitBreaker.Call(func() error {
		return sendToWay4(db, req, stt)
	})

	duration := time.Since(start)
	PerfMonitor.RecordResponse(duration)

	if err != nil {
		AppMetrics.IncrementFailure()
		PerfMonitor.RecordError()
		return err
	}

	AppMetrics.IncrementSuccess()
	return nil
}

func sendToWay4(db *sql.DB, req model_get_info.GET_UFX_INFO_MODEL, stt string) error {
	data := interface{}(nil)
	funcName := ""
	switch stt {
	case "addFull":
		var err error
		data, err = helper.SetAddVisaCardFull(req)
		if err != nil {
			return fmt.Errorf("error setting add visa card full: %v", err)
		}
		funcName = "ADD_VISA_CARD_FULL"
	case "addAccount":
		var err error
		data, err = helper.SetAddAccountToClient(req)
		if err != nil {
			return fmt.Errorf("error setting add account to client: %v", err)
		}
		funcName = "ADD_ACCOUNT_TO_CLIENT"
	case "addCIF":
		var err error
		data, err = helper.SetClientAddOrUpdate(req)
		if err != nil {
			return fmt.Errorf("error setting client add or update: %v", err)
		}
		funcName = "ADD_CIF_CLIENT"
	case "AddOrUpdate":
		var err error
		data, err = helper.SetAddClientAndAccount(req)
		if err != nil {
			return fmt.Errorf("error setting add client and account: %v", err)
		}
		funcName = "ADD_OR_UPDATE_CLIENT_AND_ACCOUNT"
	case "UpdateMember":
		var err error
		data, err = helper.SetUpdateMemberCardAccount(req)
		if err != nil {
			return fmt.Errorf("error setting update member card account: %v", err)
		}
		funcName = "UPDATE_MEMBER_CARD_ACCOUNT"
	case "UpdateShortName":
		var err error
		data, err = helper.SetUpdateShortName(req)
		if err != nil {
			return fmt.Errorf("error setting update short name: %v", err)
		}
		funcName = "UPDATE_SHORT_NAME"
	default:
		return fmt.Errorf("unknown status: %s", stt)
	}

	xmlData, err := xml.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling data: %v", err)
	}

	// Clean up empty XML tags that cause service errors
	xmlData = cleanupEmptyXMLTags(xmlData)

	// set log xml file before send to way4
	SetLogInfo(&model_log.LogInfo{
		RequestId:        getStringValue(req.CUSTOMER_NO),
		ServiceName:      os.Getenv("SERVICE_NAME"),
		FunctionName:     funcName,
		TransTitle:       "SEND_FILE",
		TransStatus:      "INFO",
		TransCode:        "200",
		TransMessage:     "information",
		TransDescription: "xml file before send to way4",
		Data:             string(xmlData),
	})
	println("after logg:>>>>")
	println("request:", string(xmlData))
	xmlString := xml.Header + string(xmlData)
	payload, errr := http.NewRequest("POST", os.Getenv("WAY4_URL"), bytes.NewBuffer([]byte(xmlString)))
	if errr != nil {
		log.Fatalf("Error creating request: %v", errr)
	}

	payload.Header.Set("Content-Type", "application/xml")

	// ใช้ HTTP client จาก pool
	client := way4HttpClientPool.GetClient()
	resp, err := client.Do(payload)
	if err != nil {
		return fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response body: %v", err)
	}
	println("body:", string(body))
	var resData model_response.SendFileResponse
	err = xml.Unmarshal(body, &resData)
	if err != nil {
		return fmt.Errorf("error unmarshalling response: %v", err)
	}

	println("resss:", resData.RespCode)

	// check send file success or not if success should be "0"
	if resData.RespCode == "0" {
		// update status
		if err := repository.Init(db); err != nil {
			return err
		}
		defer repository.Close()

		result, err := repository.UpdateGenStatus("O", getStringValue(req.ID), getStringValue(req.CUSTOMER_NO))
		if err != nil {
			SetLogInfo(&model_log.LogInfo{
				RequestId:        getStringValue(req.CUSTOMER_NO),
				ServiceName:      os.Getenv("SERVICE_NAME"),
				FunctionName:     funcName,
				TransTitle:       "UPDATE_ADD_ACC_TO_CLIENT_STATUS",
				TransStatus:      "FAILED",
				TransCode:        "400",
				TransMessage:     "updated failed",
				TransDescription: "update status when generate file successed",
				Data:             result,
			})
			return err
		}
		// set log update status success
		SetLogInfo(&model_log.LogInfo{
			RequestId:        getStringValue(req.CUSTOMER_NO),
			ServiceName:      os.Getenv("SERVICE_NAME"),
			FunctionName:     funcName,
			TransTitle:       "UPDATE_STATUS",
			TransStatus:      "SUCCESS",
			TransCode:        "200",
			TransMessage:     "updated successful",
			TransDescription: "update status when generate file successed",
			Data:             result,
		})
		// set log update status success
		SetLogInfo(&model_log.LogInfo{
			RequestId:        getStringValue(req.CUSTOMER_NO),
			ServiceName:      os.Getenv("SERVICE_NAME"),
			FunctionName:     funcName,
			TransTitle:       "SEND_FILE",
			TransStatus:      "SUCCESS",
			TransCode:        "200",
			TransMessage:     "successful",
			TransDescription: "send ufx file to way4 successed",
			Data:             string(body),
		})
	} else {
		log.Println("update status F:", getStringValue(req.CUSTOMER_NO))
		// update status
		if err := repository.Init(db); err != nil {
			return err
		}
		defer repository.Close()

		result, err := repository.UpdateGenStatus("F", getStringValue(req.ID), getStringValue(req.CUSTOMER_NO))
		if err != nil {
			// set log update status failed
			SetLogInfo(&model_log.LogInfo{
				RequestId:        getStringValue(req.CUSTOMER_NO),
				ServiceName:      os.Getenv("SERVICE_NAME"),
				FunctionName:     funcName,
				TransTitle:       "UPDATE_STATUS",
				TransStatus:      "FAILED",
				TransCode:        "400",
				TransMessage:     "updated failed",
				TransDescription: "update new add account to client status when generate file failed",
				Data:             result,
			})
			return err
		}
		// set log update status failed
		SetLogInfo(&model_log.LogInfo{
			RequestId:        getStringValue(req.CUSTOMER_NO),
			ServiceName:      os.Getenv("SERVICE_NAME"),
			FunctionName:     funcName,
			TransTitle:       "UPDATE_STATUS",
			TransStatus:      "SUCCESS",
			TransCode:        "200",
			TransMessage:     "updated successful",
			TransDescription: "update new add account to client status when generate file failed",
			Data:             result,
		})
		// set log send file failed
		SetLogInfo(&model_log.LogInfo{
			RequestId:        getStringValue(req.CUSTOMER_NO),
			ServiceName:      os.Getenv("SERVICE_NAME"),
			FunctionName:     funcName,
			TransTitle:       "SEND_FILE",
			TransStatus:      "FAILED",
			TransCode:        "500",
			TransMessage:     "failed to send file",
			TransDescription: "send ufx file to way4 not successed",
			Data:             string(body),
		})
	}
	return nil
}

// getStringValue safely extracts a string value from an interface.
// func getStringValue(value interface{}) string {
// 	if value == nil {
// 		return ""
// 	}
// 	return value.(string)
// }

func isRetryableError(err error) bool {
	// Implement your logic to determine if the error is retryable
	// For example, you can check if it's a network-related error
	return true
}

// cleanupEmptyXMLTags removes empty XML tags that cause service errors
func cleanupEmptyXMLTags(xmlData []byte) []byte {
	xmlString := string(xmlData)

	// Define patterns for empty tags that should be removed
	emptyTagPatterns := []string{
		`<PhoneList>\s*</PhoneList>`,
		`<PhoneList></PhoneList>`,
		`<BaseAddress>\s*</BaseAddress>`,
		`<BaseAddress></BaseAddress>`,
		`<PlasticInfo>\s*</PlasticInfo>`,
		`<PlasticInfo></PlasticInfo>`,
	}

	// Remove empty tags
	for _, pattern := range emptyTagPatterns {
		re := regexp.MustCompile(pattern)
		xmlString = re.ReplaceAllString(xmlString, "")
	}

	return []byte(xmlString)
}
