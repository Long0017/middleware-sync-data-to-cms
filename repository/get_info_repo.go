package repository

import (
	"database/sql"
	"fmt"
	model_get_info "jdbbank/cms_middleware_generate_ufx/model/get_info"
)

// ฟังก์ชันใหม่ที่รองรับ pagination
func GetInfo(conn *sql.DB, stt string, limit int, offset int) ([]model_get_info.GET_UFX_INFO_MODEL, error) {
	// check env is UAT or PROD
	// schema := ""
	// if os.Getenv("PROFILE") == "UAT" {
	// 	schema = "CMSWAY4UAT"
	// } else if os.Getenv("PROFILE") == "PRO" {
	// 	schema = "CMSWAY4"
	// }

	baseQuery := `
	SELECT  
		ID, TITLE, CUSTOMER_NO, FIRSTNAME, LASTNAME, MIDDLENAME, SECURITYNAME, MARITALSTATUS, POSITION, COMPANYNAME, 
		COMPANYTRADENAME, BIRTHDATE, BIRTH_COUNTRY, SHORT_NAME, COUNTRY, BIRTHPLACE, BIRTHNAME, PHONETYPE, TELEPHONE,
		MOBILE_NUMBER, ADDRESSLINE1, ADDRESSLINE2, ADDRESSLINE3, ADDRESSLINE4, KEY_ID, MOD_NO,
		ACTION_CODE, TIME_IN, STATUS, RESPONSE, CIF_CREATION_DATE, ATM_ACC_NO, ATM_CARD_NO,
		CARD_TYPE, CHECKER_DT_STAMP_CARD, AC_DESC, DOCUMENT_TYPE, DOCUMENT_REF_NO,
		P_NATIONAL_ID, PASSPORT_NO, EXP_SUB_DATE, ACTUAL_SUB_DATE, VALID_TILL, DOC_CATEGORY,
		DOCUMENT_NAME, BRANCH_CODE, CARDTYPE, CARD_FNAME, CARD_LNAME, CUST_AC_NO, CCY, ACCOUNT_PRODUCT_NAME, ACCOUNT_PRODUCT_ID,
		CARD_PRODUCT_NAME, CARD_PRODUCT_ID, GENDER  
	FROM VW_GET_UFX_INFO 
	WHERE STATUS = :status
	ORDER BY TIME_IN ASC
	OFFSET :offset ROWS FETCH NEXT :limit ROWS ONLY`

	rows, err := conn.Query(baseQuery,
		sql.Named("status", stt),
		sql.Named("offset", offset),
		sql.Named("limit", limit))

	if err != nil {
		return nil, fmt.Errorf("error executing query: %w", err)
	}
	defer rows.Close()

	var data []model_get_info.GET_UFX_INFO_MODEL
	for rows.Next() {
		var d model_get_info.GET_UFX_INFO_MODEL
		if err := rows.Scan(
			&d.ID, &d.TITLE, &d.CUSTOMER_NO, &d.FIRSTNAME, &d.LASTNAME, &d.MIDDLENAME,
			&d.SECURITYNAME, &d.MARITALSTATUS, &d.POSITION, &d.COMPANYNAME, &d.COMPANYTRADENAME,
			&d.BIRTHDATE, &d.BIRTH_COUNTRY, &d.SHORT_NAME, &d.COUNTRY, &d.BIRTHPLACE, &d.BIRTHNAME, &d.PHONETYPE, &d.TELEPHONE,
			&d.MOBILE_NUMBER, &d.ADDRESSLINE1, &d.ADDRESSLINE2, &d.ADDRESSLINE3, &d.ADDRESSLINE4, &d.KEY_ID, &d.MOD_NO,
			&d.ACTION_CODE, &d.TIME_IN, &d.STATUS, &d.RESPONSE, &d.CIF_CREATION_DATE, &d.ATM_ACC_NO, &d.ATM_CARD_NO,
			&d.CARD_TYPE, &d.CHECKER_DT_STAMP_CARD, &d.AC_DESC, &d.DOCUMENT_TYPE, &d.DOCUMENT_REF_NO,
			&d.P_NATIONAL_ID, &d.PASSPORT_NO, &d.EXP_SUB_DATE, &d.ACTUAL_SUB_DATE, &d.VALID_TILL, &d.DOC_CATEGORY,
			&d.DOCUMENT_NAME, &d.BRANCH_CODE, &d.CARDTYPE, &d.CARD_FNAME, &d.CARD_LNAME, &d.ACCOUNT_NO, &d.ACCOUNT_CCY,
			&d.ACCOUNT_PRODUCT_NAME, &d.ACCOUNT_PRODUCT_ID, &d.CARD_PRODUCT_NAME, &d.CARD_PRODUCT_ID, &d.GENDER,
		); err != nil {
			return nil, fmt.Errorf("error scanning row: %w", err)
		}
		data = append(data, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over result set: %w", err)
	}

	return data, nil
}

// เก็บ function เดิมไว้เพื่อ backward compatibility (แต่ไม่ควรใช้แล้ว)
func GetInfoLegacy(conn *sql.DB, stt string) ([]model_get_info.GET_UFX_INFO_MODEL, error) {
	// เรียกใช้ function ใหม่ด้วย default values
	return GetInfo(conn, stt, 1000, 0)
}
