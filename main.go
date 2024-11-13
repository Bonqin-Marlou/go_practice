package main

import (
	"encoding/json"
	"fmt"
	"go_template_v3/pkg/config"
	"go_template_v3/routers"
	"log"
	"strings"

	"github.com/FDSAP-Git-Org/hephaestus/apilogs"
	"github.com/FDSAP-Git-Org/hephaestus/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/joho/godotenv"
)

func init() {
	// Load environment name
	env := utils.GetEnv("ENVIRONMENT")
	loadedEnv := strings.ToLower(env)

	fmt.Println("ENVIRONMENT:", strings.ToUpper(loadedEnv))
	// Load environment settings
	if envErr := godotenv.Load(fmt.Sprintf("./envs/.env-%s", loadedEnv)); envErr != nil {
		log.Fatal("Error loading env file:", envErr)
	}

	fmt.Println("PROJECT: ", utils.GetEnv("PROJECT"))
	fmt.Println("DESCRIPTION: ", utils.GetEnv("DESCRIPTION"))

	folders := []string{"system"}
	apilogs.CreateInitialFolder(folders)

	// Connect to DB
	config.PostgreSQLConnect()
}

func main() {
	app := fiber.New(fiber.Config{
		AppName:          utils.GetEnv("PROJECT"),
		CaseSensitive:    true,
		DisableKeepalive: true,
		JSONEncoder:      json.Marshal,
		JSONDecoder:      json.Unmarshal,
	})

	// CORS configuration
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET,POST,PUT,DELETE"},
		AllowHeaders: []string{"Origin, Content-Type, Accept, Authorization"},
	}))

	app.Use(logger.New())
	app.Use(recover.New())

	// Initialize API Endpoints
	routers.APIRoute(app)

	if strings.ToUpper(utils.GetEnv("SSL_MODE")) == "ENABLED" {
		fmt.Println("SSL_MODE: ENABLED")
		fmt.Println("CERTIFICATE:", utils.GetEnv("SSL_CERTIFICATE"))
		fmt.Println("KEY:", utils.GetEnv("SSL_KEY"))
		log.Fatal(app.Listen(fmt.Sprintf(":%s", utils.GetEnv("PORT"))), fiber.ListenConfig{
			CertFile:    utils.GetEnv("SSL_CERTIFICATE"),
			CertKeyFile: utils.GetEnv("SSL_KEY"),
		})
	} else {
		fmt.Println("SSL_MODE: DISABLED")
		log.Fatal(app.Listen(fmt.Sprintf(":%s", utils.GetEnv("PORT"))))
	}
}
