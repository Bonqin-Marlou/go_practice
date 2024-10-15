package model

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
