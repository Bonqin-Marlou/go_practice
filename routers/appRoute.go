package routers

import (
	"go_template_v3/pkg/config"
	jwtmiddleware "go_template_v3/pkg/middleware/jwt"
	ctrcategories "go_template_v3/pkg/services/categories/controller"
	ctrFeatureOne "go_template_v3/pkg/services/featureOne/controller"
	svcHealthcheck "go_template_v3/pkg/services/healthcheck"
	ctrLoginSystem "go_template_v3/pkg/services/loginSystem/controller"
	hndlrLoginSystem "go_template_v3/pkg/services/loginSystem/handler"
	"go_template_v3/pkg/services/loginSystem/repository"
	ctrProducts "go_template_v3/pkg/services/products/controller"
	ctrprofile "go_template_v3/pkg/services/profile/controller"
	ctrsuppliers "go_template_v3/pkg/services/suppliers/controller"

	"github.com/gofiber/fiber/v3"
)

func APIRoute(app *fiber.App) {
	// Public and Private Groups
	publicV1 := app.Group("/api/public/v1")
	privateV1 := app.Group("/api/private/v1", jwtmiddleware.JWTMiddleware)

	// ✅ Apply JWT middleware to all private routes
	// privateV1.Use(jwt.JWTMiddleware())

	// HealthCheck
	publicV1.Get("/", svcHealthcheck.HealthCheck)
	privateV1.Get("/", svcHealthcheck.HealthCheck)

	// Sample Endpoint
	sampleEndpoint := publicV1.Group("/sample")
	sampleEndpoint.Get("/", ctrFeatureOne.GetSampleData)

	bookhandler := &ctrFeatureOne.BookHandler{}
	privateV1.Post("/book/create", bookhandler.CreateBook)

	// --- Setup Login System ---
	db := &config.DBConnList[0]                                             // pick the first database
	userRepo := &repository.UserRepository{DB: db}                          // repository with DB
	authService := &ctrLoginSystem.AuthService{UserRepo: userRepo}          // service with repo
	loginHandler := &hndlrLoginSystem.AuthHandler{AuthService: authService} // handler with service

	// Authentication Endpoints
	publicV1.Post("/auth/login", loginHandler.Login)
	privateV1.Post("/auth/logout", loginHandler.Logout) // JWTMiddleware will populate c.Locals("user")
	publicV1.Post("auth/refresh", loginHandler.Refresh)

	// --- Profile Endpoints ---
	profileController := &ctrprofile.ProfileController{UserRepo: userRepo}
	protectedProfileEndpoint := privateV1.Group("/profile")
	protectedProfileEndpoint.Get("/", profileController.GetProfile)

	// --- Proucts Endpoints ---
	productsController := &ctrProducts.ProductHandler{}
	protectedProductEndpoint := privateV1.Group("/products")
	protectedProductEndpoint.Get("/", productsController.GetAllProducts)
	protectedProductEndpoint.Post("/add", productsController.CreateProduct)

	// --- Suppliers Endpoints ----
	suppliersController := &ctrsuppliers.SupplierHandler{}
	protectedSupplierEndpoint := privateV1.Group("/suppliers")
	protectedSupplierEndpoint.Get("/", suppliersController.GelAllSuppliers)

	// --- Categories Endpoints ----
	categoriesController := &ctrcategories.CategoriesHandler{}
	protectedCategoriesEndpoint := privateV1.Group("/categories")
	protectedCategoriesEndpoint.Get("/", categoriesController.GetAllCategories)

}
