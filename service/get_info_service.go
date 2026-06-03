package service

import (
	"database/sql"
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
	"jdbbank/cms_middleware_generate_ufx/repository"
	"sync"
)

// แก้ไขให้รองรับ pagination
func GetInfoService(wg *sync.WaitGroup, conn *sql.DB, stt string, limit int, offset int) ([]model_get_info.GET_UFX_INFO_MODEL, error) {
	defer wg.Done()

	// เรียกใช้ฟังก์ชันใหม่ที่รองรับ pagination
	response, err := repository.GetInfo(conn, stt, limit, offset)
	if err != nil {
		return []model_get_info.GET_UFX_INFO_MODEL{}, err
	}
	return response, nil
}

// เก็บฟังก์ชันเดิมไว้เพื่อ backward compatibility
func GetInfoServiceLegacy(wg *sync.WaitGroup, conn *sql.DB, stt string) ([]model_get_info.GET_UFX_INFO_MODEL, error) {
	defer wg.Done()

	// ใช้ฟังก์ชันใหม่ด้วย default values
	response, err := repository.GetInfo(conn, stt, 1000, 0)
	if err != nil {
		return []model_get_info.GET_UFX_INFO_MODEL{}, err
	}
	return response, nil
}
