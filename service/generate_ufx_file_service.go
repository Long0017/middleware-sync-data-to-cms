package service

import (
	"database/sql"
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	"jdbbank/cms_middleware_generate_ufx/util"
	"log"
	"sync"
)

func GenerateUfxFileService(db *sql.DB, wg *sync.WaitGroup, data []model_get_info.GET_UFX_INFO_MODEL) {
	defer wg.Done()

	// ใช้ semaphore เพื่อควบคุมจำนวน goroutine
	maxWorkers := 10
	semaphore := make(chan struct{}, maxWorkers)

	var processWg sync.WaitGroup

	for _, item := range data {
		processWg.Add(1)

		go func(md model_get_info.GET_UFX_INFO_MODEL) {
			defer processWg.Done()

			// ขอ permission ก่อนทำงาน
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// ประมวลผลรายการ
			processItem(db, md)
		}(item)
	}

	processWg.Wait()
}

// ประมวลผลรายการแต่ละรายการ
func processItem(db *sql.DB, md model_get_info.GET_UFX_INFO_MODEL) {
	println("CIF:", getStringValue(md.CUSTOMER_NO))
	if getStringValue(md.STATUS) == "N" {
		// check if have account and account length = 17
		if getStringValue(md.ACCOUNT_NO) != "" && len(getStringValue(md.ACCOUNT_NO)) == 17 {
			// when adding full client
			if err := util.GenerateUFXFile(db, md, "addFull"); err != nil {
				log.Printf("Error generating UFX file for addFull: %v", err)
			}
		}
	} else if getStringValue(md.STATUS) == "U" {
		// *******
		if err := util.GenerateUFXFile(db, md, "addCIF"); err != nil {
			log.Printf("Error generating UFX file for addOrUpdate CIF: %v", err)
		}
	} else if getStringValue(md.STATUS) == "M" {
		// *******
		if err := util.GenerateUFXFile(db, md, "UpdateMember"); err != nil {
			log.Printf("Error generating UFX file for Update account member card: %v", err)
		}
	} else if getStringValue(md.STATUS) == "A" {
		// when adding account to client
		if err := util.GenerateUFXFile(db, md, "addAccount"); err != nil {
			log.Printf("Error generating UFX file for addAccount: %v", err)
		}
	} else if getStringValue(md.STATUS) == "S" {
		// update short name
		if err := util.GenerateUFXFile(db, md, "UpdateShortName"); err != nil {
			log.Printf("Error generating UFX file for UpdateShortName: %v", err)
		}
	}
}
