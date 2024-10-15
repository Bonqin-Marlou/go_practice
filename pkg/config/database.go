package config

import (
	"context"
	"fmt"
	"go_template_v3/pkg/global/model"
	"strconv"

	"github.com/FDSAP-Git-Org/hephaestus/encryption"
	"github.com/FDSAP-Git-Org/hephaestus/utils"
	"github.com/go-redis/redis/v8"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	// ADD DATABASE CONNECTION VARIABLE HERE
	DBConnOasis      *gorm.DB
	DBConnRose       *gorm.DB
	DBConnPayOSphere *gorm.DB

	DBErr error

	RedisClient *redis.Client
	RedisError  error
)

func DecryptDBConfig() (*model.Database, error) {
	// CREDENTIALS
	host, encErr := encryption.Decrypt(utils.GetEnv("POSTGRES_HOST"), utils.GetEnv("SECRET_KEY"))
	if encErr != nil {
		return nil, encErr
	}
	user, encErr := encryption.Decrypt(utils.GetEnv("POSTGRES_USERNAME"), utils.GetEnv("SECRET_KEY"))
	if encErr != nil {
		return nil, encErr
	}
	pass, encErr := encryption.Decrypt(utils.GetEnv("POSTGRES_PASSWORD"), utils.GetEnv("SECRET_KEY"))
	if encErr != nil {
		return nil, encErr
	}
	// DATABASE
	DBName, encErr := encryption.Decrypt(utils.GetEnv("OTTO_PAYOSPHERE"), utils.GetEnv("SECRET_KEY"))
	if encErr != nil {
		return nil, encErr
	}

	port, _ := strconv.Atoi(utils.GetEnv("POSTGRES_PORT"))
	decrypted := model.Database{
		Host:     host,
		Username: user,
		Password: pass,
		Port:     port,
		DBName:   DBName,
		SSLMode:  utils.GetEnv("POSTGRES_SSL_MODE"),
		Timezone: utils.GetEnv("POSTGRES_TIMEZONE"),
	}

	return &decrypted, nil
}

func PostgreSQLConnect() bool {
	// Decrypt the database configuration
	decData, decErr := DecryptDBConfig()
	if decErr != nil {
		fmt.Printf("Database config decryption error: %s\n", decErr.Error())
		return false
	}

	// DATABASE CONNECTION FOR POSphere
	// PAYOSPHERE DATABASE
	POSphereConn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=%s",
		decData.Host, decData.Username, decData.Password,
		decData.DBName, decData.Port,
		decData.SSLMode, decData.Timezone)

	DBConnPayOSphere, DBErr = gorm.Open(postgres.Open(POSphereConn), &gorm.Config{})
	if DBErr != nil {
		fmt.Printf("Error connecting to database: %s\n", DBErr)
		fmt.Println("DATABASEB CONNECTION STATUS: ☠")
		return false
	}

	fmt.Println("DATABASEB CONNECTION STATUS: ✔")
	return true
}

func RedisConnect(address, password string) bool {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     address,
		Password: password,
		DB:       0,
	})

	ping, err := RedisClient.Ping(context.Background()).Result()
	if err != nil {
		fmt.Println("Can't ping redis:", err)
		return false
	}

	fmt.Println("PING REDIS:", ping)
	return true
}
