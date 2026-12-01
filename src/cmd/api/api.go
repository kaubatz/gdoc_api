package api

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // a imagem Alpine não tem a base de fusos horários

	openapi "gdoc-api/api"
	"gdoc-api/src/cmd/api/controller"
	"gdoc-api/src/config/database"
	"gdoc-api/src/infra/mail"
	"gdoc-api/src/infra/repository"
	"gdoc-api/src/infra/storage"
	"gdoc-api/src/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func Init() {
	// limite do corpo = limite do upload; acima disso o Fiber responde 413
	maxUploadMB := 20
	if v := os.Getenv("MAX_UPLOAD_SIZE_MB"); v != "" {
		mb, err := strconv.Atoi(v)
		if err != nil || mb < 1 {
			log.Fatal("MAX_UPLOAD_SIZE_MB inválida")
		}
		maxUploadMB = mb
	}

	app := fiber.New(fiber.Config{
		BodyLimit: maxUploadMB * 1024 * 1024,
		// erros do próprio Fiber (rota inexistente, corpo grande...) no mesmo formato da API: string JSON
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code, message := fiber.StatusInternalServerError, "Erro interno"

			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) {
				code, message = fiberErr.Code, fiberErr.Message
			} else {
				log.Println(err)
			}

			return c.Status(code).JSON(message)
		},
	})

	// origens do front autorizadas, separadas por vírgula
	allowedOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost:3000"
	}

	app.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	app.Get("/", func(c *fiber.Ctx) error {
		// Send a string response to the client
		return c.SendString("Hello, World 👋!")
	})

	app.Get("/openapi.yaml", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "application/yaml")
		return c.Send(openapi.Spec)
	})

	app.Get("/swagger", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
		return c.SendString(openapi.SwaggerUI)
	})

	Routes(app)

	port := os.Getenv("HOST_PORT")
	log.Fatal(app.Listen(":" + port))
}

func Routes(app *fiber.App) {
	db, err := database.Init()
	if err != nil {
		log.Fatal(err)
	}

	userRepository := repository.NewUserRepository(db)
	companyRepository := repository.NewCompanyRepository(db)
	buildingRepository := repository.NewBuildingRepository(db)
	documentTypeRepository := repository.NewDocumentTypeRepository(db)
	documentRepository := repository.NewDocumentRepository(db)

	tokenSecret := os.Getenv("AUTH_TOKEN_SECRET")
	if tokenSecret == "" {
		log.Fatal("AUTH_TOKEN_SECRET não definida")
	}

	// validade do token em minutos, padrão 30
	tokenTTL := 30 * time.Minute
	if v := os.Getenv("AUTH_TOKEN_TTL_MINUTES"); v != "" {
		minutes, err := strconv.Atoi(v)
		if err != nil || minutes < 1 {
			log.Fatal("AUTH_TOKEN_TTL_MINUTES inválida")
		}
		tokenTTL = time.Duration(minutes) * time.Minute
	}

	authService := service.NewAuthService(userRepository, tokenSecret, tokenTTL)
	userService := service.NewUserService(userRepository)
	companyService := service.NewCompanyService(companyRepository)
	buildingService := service.NewBuildingService(buildingRepository)
	documentTypeService := service.NewDocumentTypeService(documentTypeRepository)
	// pasta dos PDFs; no container é um volume (Dockerfile)
	storagePath := os.Getenv("STORAGE_LOCAL_PATH")
	if storagePath == "" {
		storagePath = "./var/documents"
	}
	fileStorage, err := storage.NewLocalStorage(storagePath)
	if err != nil {
		log.Fatalf("STORAGE_LOCAL_PATH: %v", err)
	}

	documentService := service.NewDocumentService(documentRepository, documentTypeRepository, fileStorage)

	startAlerts(repository.NewAlertRepository(db))

	authController := controller.NewAuthController(authService)
	userController := controller.NewUserController(userService)
	companyController := controller.NewCompanyController(companyService)
	buildingController := controller.NewBuildingController(buildingService)
	documentTypeController := controller.NewDocumentTypeController(documentTypeService)
	documentController := controller.NewDocumentController(documentService)

	app.Post("/auth/login", authController.Login)

	app.Post("/user", userController.Post)
	app.Get("/user", userController.GetAll)
	app.Get("/user/:id", userController.GetById)
	app.Put("/user/:id", userController.Put)
	app.Delete("/user/:id", userController.Delete)

	app.Post("/company", companyController.Post)
	app.Get("/company", companyController.GetAll)
	app.Get("/company/:id", companyController.GetById)
	app.Put("/company/:id", companyController.Put)
	app.Delete("/company/:id", companyController.Delete)

	app.Post("/building", buildingController.Post)
	app.Get("/building", buildingController.GetAll)
	app.Get("/building/:id", buildingController.GetById)
	app.Put("/building/:id", buildingController.Put)
	app.Delete("/building/:id", buildingController.Delete)

	// antes de /document/:id, para "type" não ser lido como id
	app.Post("/document/type", documentTypeController.Post)
	app.Get("/document/type", documentTypeController.GetAll)
	app.Get("/document/type/:id", documentTypeController.GetById)
	app.Put("/document/type/:id", documentTypeController.Put)
	app.Delete("/document/type/:id", documentTypeController.Delete)

	app.Post("/document", documentController.Post)
	app.Get("/document", documentController.GetAll)
	app.Get("/document/:id", documentController.GetById)
	app.Put("/document/:id", documentController.Put)
	app.Delete("/document/:id", documentController.Delete)
	app.Post("/document/:id/file", documentController.PostFile)
	app.Get("/document/:id/file", documentController.GetFile)
}

// alertas de prazo por e-mail, a cada hora; desligados sem MAIL_TOKEN
func startAlerts(alertRepository repository.AlertRepository) {
	token := os.Getenv("MAIL_TOKEN")
	if token == "" {
		log.Println("MAIL_TOKEN não definido: alertas de prazo por e-mail desativados")
		return
	}

	mailboxId := os.Getenv("MAIL_MAILBOX_ID")
	if mailboxId == "" {
		log.Fatal("MAIL_MAILBOX_ID não definido (id da caixa de e-mail na Hostinger)")
	}

	displayName := os.Getenv("MAIL_DISPLAY_NAME")
	if displayName == "" {
		displayName = "GDoc App"
	}

	mailer := mail.NewHostingerMail(token, mailboxId, displayName)

	daysBefore, err := parseDaysBefore(os.Getenv("ALERT_DAYS_BEFORE"))
	if err != nil {
		log.Fatal(err)
	}

	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		log.Fatal(err)
	}

	alertService := service.NewAlertService(alertRepository, mailer, daysBefore, location)

	go func() {
		for {
			if err := alertService.Run(time.Now()); err != nil {
				log.Printf("alertas: %v", err)
			}
			time.Sleep(time.Hour)
		}
	}()
}

// "30,7,1" -> [30 7 1]; vazio usa o padrão 30,7,1
func parseDaysBefore(value string) ([]int, error) {
	if strings.TrimSpace(value) == "" {
		value = "30,7,1"
	}

	days := []int{}
	for _, part := range strings.Split(value, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || n < 0 {
			return nil, fmt.Errorf("ALERT_DAYS_BEFORE inválida: %q", value)
		}
		days = append(days, n)
	}

	return days, nil
}
