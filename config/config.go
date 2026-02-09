package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var (
	MongoURI  string
	DBName    string
	JWTSecret []byte
)

func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error in .env")
	}
	MongoURI = os.Getenv("MONGO_URI")
	DBName = os.Getenv("DB_NAME")
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("secret key is empty")
	}
	JWTSecret = []byte(secret)
}
