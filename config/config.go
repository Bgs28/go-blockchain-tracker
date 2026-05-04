package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// all configuration from .env
type Config struct{
	DBHost		string
	DBPort 		string
	DBUser 		string
	DBPassword 	string
	DBName		string

	JWTSecret 	string

	EtherscanAPIKey string
	EtherscanBaseURL string

	AppPort string
	TrackerInterval string
}

// LoadConfig read .env file and return Config Struct
func LoadConfig() *Config{
	
	// read .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	return &Config{
		DBHost: os.Getenv("DB_HOST"),
		DBPort: os.Getenv("DB_PORT"),
		DBUser: os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName: os.Getenv("DB_NAME"),

		JWTSecret: os.Getenv("JWT_SECRET"),

		EtherscanAPIKey: os.Getenv("ETHERSCAN_API_KEY"),
		EtherscanBaseURL: os.Getenv("ETHERSCAN_BASE_URL"),

		AppPort: os.Getenv("APP_PORT"),
		TrackerInterval: os.Getenv("TRACKER_INTERVAL"),
	}
}

// InitDB for Connection to MySQL Database
func InitDB(cfg *Config) *sql.DB {
	// Format Connection: user:password@tcp(host:port)/dbname
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to Open Connection to Database", err)
	}

	// make sure database is really running
	err = db.Ping()
	if err != nil {
		log.Fatal("Failed Connection to Database")
	}

	log.Println("Database Connected successfully")
	return db

}