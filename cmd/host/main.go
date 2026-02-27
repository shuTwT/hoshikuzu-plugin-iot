package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/hashicorp/go-hclog"
	iotfiber "github.com/shutwt/hoshikuzu-plugin-iot/pkg/fiber"
	"github.com/shutwt/hoshikuzu-plugin-iot/pkg/host"
)

func main() {
	pluginPath := os.Getenv("IOT_PLUGIN_PATH")
	if pluginPath == "" {
		pluginPath = "./bin/iot-plugin"
	}

	hclogger := hclog.New(&hclog.LoggerOptions{
		Name:  "iot-host",
		Level: hclog.Info,
	})

	manager := host.NewIoTManager(pluginPath, hclogger)
	if err := manager.Start(); err != nil {
		log.Fatalf("Failed to start plugin manager: %v", err)
	}
	defer manager.Stop()

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New())

	handler := iotfiber.NewIoTHandler(manager)
	handler.RegisterRoutes(app)

	go func() {
		if err := app.Listen(":3001"); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	hclogger.Info("IoT Host server started on :3001")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	hclogger.Info("Shutting down server...")
	if err := app.Shutdown(); err != nil {
		hclogger.Error("Error during shutdown", "error", err)
	}
}
