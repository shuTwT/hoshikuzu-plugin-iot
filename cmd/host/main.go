package main

import (
	"io"
	"log"
	"net/http"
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

	assetsFS, err := getAssetsFS()
	if err != nil {
		log.Fatalf("Failed to get assets FS: %v", err)
	}
	httpFS := http.FS(assetsFS)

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

	app.Use(func(c *fiber.Ctx) error {
		path := c.Path()

		if len(path) >= 4 && path[:4] == "/api" {
			return c.Next()
		}

		file, err := httpFS.Open(path)
		if err == nil {
			stat, err := file.Stat()
			file.Close()
			if err == nil && !stat.IsDir() {
				return c.Next()
			}
		}

		indexFile, err := httpFS.Open("index.html")
		if err != nil {
			return c.Next()
		}
		defer indexFile.Close()

		content, err := io.ReadAll(indexFile)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to read index.html")
		}

		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.Send(content)
	})

	app.Use("/*", func(c *fiber.Ctx) error {
		path := c.Path()
		if path == "/" {
			path = "/index.html"
		}

		file, err := httpFS.Open(path)
		if err != nil {
			return fiber.ErrNotFound
		}
		defer file.Close()

		stat, err := file.Stat()
		if err != nil {
			return fiber.ErrNotFound
		}

		if stat.IsDir() {
			return fiber.ErrNotFound
		}

		content, err := io.ReadAll(file)
		if err != nil {
			return fiber.ErrNotFound
		}

		contentType := "application/octet-stream"
		if len(path) >= 5 && path[len(path)-5:] == ".html" {
			contentType = "text/html; charset=utf-8"
		} else if len(path) >= 4 && path[len(path)-4:] == ".css" {
			contentType = "text/css; charset=utf-8"
		} else if len(path) >= 3 && path[len(path)-3:] == ".js" {
			contentType = "application/javascript; charset=utf-8"
		}

		c.Set("Content-Type", contentType)
		return c.Send(content)
	})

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
