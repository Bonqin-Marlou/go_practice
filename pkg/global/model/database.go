package model

import (
	"github.com/go-redis/redis/v8"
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

type (
	Database struct {
		Username   string
		Password   string
		Host       string
		DBPOSphere string
		DBOasis    string
		DBRose     string
		DBName     string
		Port       int
		SSLMode    string
		Timezone   string
	}

	Redis struct {
		RedisAddress string
		Password     string
	}
)
