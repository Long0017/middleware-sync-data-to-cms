package repository

import (
	"database/sql"
	"fmt"
	"os"
)

var (
	updateStmt *sql.Stmt
	db         *sql.DB
)

// Initialize the prepared statement once and reuse it
func Init(database *sql.DB) error {
	var err error

	// close old statement (if any)
	if updateStmt != nil {
		updateStmt.Close()
	}

	db = database

	// check env is UAT or PROD
	schema := ""
	if os.Getenv("PROFILE") == "UAT" {
		schema = "CMSWAY4UAT"
	} else if os.Getenv("PROFILE") == "PRO" {
		schema = "CMSWAY4"
	}

	// updateStmt, err = db.Prepare("UPDATE " + schema + ".CMS_UPDATE_CIF_WAY4_VL_NEW SET STATUS = :status WHERE ID = :id AND CUSTOMER_NO = :custNo")
	updateStmt, err = db.Prepare("UPDATE " + schema + ".CMS_UPDATE_CIF_WAY4 SET STATUS = :status WHERE ID = :id AND CUSTOMER_NO = :custNo")
	if err != nil {
		return fmt.Errorf("cannot prepare update statement: %w", err)
	}
	return nil
}

// Function to update status
func UpdateGenStatus(status, id, custNo string) (sql.Result, error) {
	if updateStmt == nil {
		return nil, fmt.Errorf("update statement is not initialized")
	}

	result, err := updateStmt.Exec(
		sql.Named("status", status),
		sql.Named("id", id),
		sql.Named("custNo", custNo),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot execute update: %w", err)
	}
	return result, nil
}

// เพิ่มฟังก์ชันสำหรับ cleanup
func Close() error {
	if updateStmt != nil {
		return updateStmt.Close()
	}
	return nil
}
