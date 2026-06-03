package controller

import (
	"fmt"
	"jdbbank/cms_middleware_generate_ufx/connection"
	"jdbbank/cms_middleware_generate_ufx/service"
	"log"
	"sync"
)

func MainController() {
	// Create a new WaitGroup
	var wg sync.WaitGroup
	// Connect to database
	db, err := connection.ConnectDB()
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// ใช้ฟังก์ชันใหม่หรือเรียกใช้ BatchController แทน
	wg.Add(1)
	data, err := service.GetInfoServiceLegacy(&wg, db, "N") // ใช้ legacy function
	if err != nil {
		fmt.Println(err)
	}
	wg.Wait() // Wait for the first set of tasks to complete
	log.Println("Fetched data for status N, count:", len(data))
	wg.Add(1)
	service.GenerateUfxFileService(db, &wg, data)

	wg.Wait() // Wait for the second set of tasks to complete
	println("Done N")

	wg.Add(1)
	data, err = service.GetInfoServiceLegacy(&wg, db, "A") // ใช้ legacy function
	if err != nil {
		fmt.Println(err)
	}
	wg.Add(1)
	service.GenerateUfxFileService(db, &wg, data)

	wg.Wait()
	println("Done A")
}
