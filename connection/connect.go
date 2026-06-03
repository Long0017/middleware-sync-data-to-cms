package connection

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	oracle "github.com/sijms/go-ora/v2"
)

// getEnv retrieves the value of the environment variable named by the key.
// It returns an error if the environment variable is not set.
func getEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("environment variable %s is not set", key)
	}
	return value, nil
}

// getEnvVars retrieves and validates the required environment variables.
func getEnvVars(keys []string) (map[string]string, error) {
	env := make(map[string]string)
	for _, key := range keys {
		value, err := getEnv(key)
		if err != nil {
			return nil, err
		}
		env[key] = value
	}
	return env, nil
}

// parsePort converts the port from string to integer.
func parsePort(portStr string) (int, error) {
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return 0, fmt.Errorf("invalid port value: %v", err)
	}
	return port, nil
}

// ConnectDB establishes a connection to the database using environment variables.
func ConnectDB() (*sql.DB, error) {
	// Retrieve and validate environment variables
	envVars := []string{"SERVER", "PORT", "SERVICE", "USERNAME", "PASSWORD"}
	env, err := getEnvVars(envVars)
	if err != nil {
		return nil, err
	}

	// Convert port to integer
	// port, err := parsePort(env["PORT"]) // this got problem
	port, err := parsePort("1521") // fix port
	if err != nil {
		return nil, err
	}

	// Build the connection string
	connStr := oracle.BuildUrl(env["SERVER"], port, env["SERVICE"], env["USERNAME"], env["PASSWORD"], nil)

	// Establish the database connection
	conn, err := sql.Open("oracle", connStr)
	if err != nil {
		return nil, fmt.Errorf("error opening database connection: %v", err)
	}

	// ตั้งค่า connection pool - ปรับให้เหมาะสมกับ 50 workers
	conn.SetMaxOpenConns(70)                  // ลดจาก 150 เป็น 70 (50 workers + 20 overhead)
	conn.SetMaxIdleConns(25)                  // ลดจาก 50 เป็น 25
	conn.SetConnMaxLifetime(25 * time.Minute) // ลดจาก 30 เป็น 25 นาที
	conn.SetConnMaxIdleTime(10 * time.Minute) // คงเดิม

	// Ping the database to ensure connection is successful
	if err = conn.Ping(); err != nil {
		conn.Close() // Ensure the connection is closed if ping fails
		return nil, fmt.Errorf("error pinging database: %v", err)
	}

	log.Println("Connected to database successfully.")
	return conn, nil
}
