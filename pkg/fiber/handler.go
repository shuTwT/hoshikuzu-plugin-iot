package fiber

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/shutwt/hoshikuzu-plugin-iot/pkg/host"
)

type IoTHandler struct {
	manager *host.IoTManager
}

func NewIoTHandler(manager *host.IoTManager) *IoTHandler {
	return &IoTHandler{manager: manager}
}

func (h *IoTHandler) RegisterRoutes(app *fiber.App) {
	// Serve static files from plugin
	app.Get("/", h.ServeIndex)
	app.Get("/bundle.js", h.ServeBundleJS)
	app.Get("/style.css", h.ServeStyleCSS)
	app.Get("/assets/console/*", h.ServeStaticFile)
	
	api := app.Group("/api/v1/iot")
	
	// Product routes
	api.Post("/products", h.RegisterProduct)
	api.Get("/products", h.ListProducts)
	api.Get("/products/:id", h.GetProduct)
	api.Put("/products/:id", h.UpdateProduct)
	api.Delete("/products/:id", h.DeleteProduct)
	api.Put("/products/:id/enable", h.EnableProduct)
	
	// Device routes
	api.Post("/devices", h.RegisterDevice)
	api.Get("/devices", h.ListDevices)
	api.Get("/devices/:id", h.GetDevice)
	api.Put("/devices/:id", h.UpdateDevice)
	api.Delete("/devices/:id", h.DeleteDevice)
	api.Put("/devices/:id/enable", h.EnableDevice)
	
	// Device data routes
	api.Get("/devices/:id/data", h.ListDeviceData)
	
	// Frontend resources
	api.Get("/frontend/resources", h.GetFrontendResources)
}

// Static file handlers
func (h *IoTHandler) ServeIndex(c *fiber.Ctx) error {
	resources, err := h.manager.GetPlugin().GetFrontendResources(c.Context(), "")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load index page")
	}
	
	if indexHTML, ok := resources["assets/console/index.html"]; ok {
		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.Send(indexHTML)
	}
	
	return c.Status(fiber.StatusNotFound).SendString("Index page not found")
}

func (h *IoTHandler) ServeBundleJS(c *fiber.Ctx) error {
	resources, err := h.manager.GetPlugin().GetFrontendResources(c.Context(), "")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load bundle.js")
	}
	
	if bundleJS, ok := resources["assets/console/bundle.js"]; ok {
		c.Set("Content-Type", "application/javascript; charset=utf-8")
		return c.Send(bundleJS)
	}
	
	return c.Status(fiber.StatusNotFound).SendString("bundle.js not found")
}

func (h *IoTHandler) ServeStyleCSS(c *fiber.Ctx) error {
	resources, err := h.manager.GetPlugin().GetFrontendResources(c.Context(), "")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load style.css")
	}
	
	if styleCSS, ok := resources["assets/console/style.css"]; ok {
		c.Set("Content-Type", "text/css; charset=utf-8")
		return c.Send(styleCSS)
	}
	
	return c.Status(fiber.StatusNotFound).SendString("style.css not found")
}

func (h *IoTHandler) ServeStaticFile(c *fiber.Ctx) error {
	resources, err := h.manager.GetPlugin().GetFrontendResources(c.Context(), "")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to load static file")
	}
	
	filePath := c.Params("*")
	if content, ok := resources["assets/console/"+filePath]; ok {
		// Set content type based on file extension
		if len(filePath) > 3 {
			ext := filePath[len(filePath)-3:]
			switch ext {
			case ".js":
				c.Set("Content-Type", "application/javascript; charset=utf-8")
			case "css":
				c.Set("Content-Type", "text/css; charset=utf-8")
			case "tml", "htm":
				c.Set("Content-Type", "text/html; charset=utf-8")
			case "png":
				c.Set("Content-Type", "image/png")
			case "jpg", "peg":
				c.Set("Content-Type", "image/jpeg")
			case "svg":
				c.Set("Content-Type", "image/svg+xml")
			case "ico":
				c.Set("Content-Type", "image/x-icon")
			}
		}
		return c.Send(content)
	}
	
	return c.Status(fiber.StatusNotFound).SendString("File not found")
}

// Product handlers
func (h *IoTHandler) RegisterProduct(c *fiber.Ctx) error {
	var req struct {
		Name           string                 `json:"name"`
		ProductType    string                 `json:"product_type"`
		Description    string                 `json:"description"`
		Manufacturer   string                 `json:"manufacturer"`
		Model          string                 `json:"model"`
		Specifications map[string]interface{} `json:"specifications"`
		Metadata       map[string]interface{} `json:"metadata"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	product, err := h.manager.GetPlugin().RegisterProduct(
		c.Context(),
		req.Name,
		req.ProductType,
		req.Description,
		req.Manufacturer,
		req.Model,
		req.Specifications,
		req.Metadata,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(product)
}

func (h *IoTHandler) GetProduct(c *fiber.Ctx) error {
	productID := c.Params("id")
	product, err := h.manager.GetPlugin().GetProduct(c.Context(), productID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(product)
}

func (h *IoTHandler) ListProducts(c *fiber.Ctx) error {
	productType := c.Query("product_type")
	products, err := h.manager.GetPlugin().ListProducts(c.Context(), productType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(products)
}

func (h *IoTHandler) DeleteProduct(c *fiber.Ctx) error {
	productID := c.Params("id")
	err := h.manager.GetPlugin().DeleteProduct(c.Context(), productID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(fiber.Map{"message": "Product deleted successfully"})
}

func (h *IoTHandler) UpdateProduct(c *fiber.Ctx) error {
	productID := c.Params("id")
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	err := h.manager.GetPlugin().UpdateProduct(c.Context(), productID, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(fiber.Map{"message": "Product updated successfully"})
}

func (h *IoTHandler) EnableProduct(c *fiber.Ctx) error {
	productID := c.Params("id")
	enabled := c.QueryBool("enabled", true)

	err := h.manager.GetPlugin().EnableProduct(c.Context(), productID, enabled)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(fiber.Map{"message": "Product status updated successfully"})
}

// Device handlers
func (h *IoTHandler) RegisterDevice(c *fiber.Ctx) error {
	var req struct {
		Name        string                 `json:"name"`
		DeviceType  string                 `json:"device_type"`
		Protocol    string                 `json:"protocol"`
		Endpoint    string                 `json:"endpoint"`
		Description string                 `json:"description"`
		ProductID   string                 `json:"product_id"`
		ProductKey  string                 `json:"product_key"`
		DeviceKey   string                 `json:"device_key"`
		Config      map[string]interface{} `json:"config"`
		Metadata    map[string]interface{} `json:"metadata"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	device, err := h.manager.GetPlugin().RegisterDevice(
		c.Context(),
		req.Name,
		req.DeviceType,
		req.Protocol,
		req.Endpoint,
		req.Description,
		req.ProductID,
		req.Config,
		req.Metadata,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(device)
}

func (h *IoTHandler) GetDevice(c *fiber.Ctx) error {
	deviceID := c.Params("id")
	device, err := h.manager.GetPlugin().GetDevice(c.Context(), deviceID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(device)
}

func (h *IoTHandler) ListDevices(c *fiber.Ctx) error {
	deviceType := c.Query("device_type")
	status := c.Query("status")
	productID := c.Query("product_id")

	devices, err := h.manager.GetPlugin().ListDevices(c.Context(), deviceType, status, productID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(devices)
}

func (h *IoTHandler) DeleteDevice(c *fiber.Ctx) error {
	deviceID := c.Params("id")
	err := h.manager.GetPlugin().DeleteDevice(c.Context(), deviceID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(fiber.Map{"message": "Device deleted successfully"})
}

func (h *IoTHandler) UpdateDevice(c *fiber.Ctx) error {
	deviceID := c.Params("id")
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	err := h.manager.GetPlugin().UpdateDevice(c.Context(), deviceID, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(fiber.Map{"message": "Device updated successfully"})
}

func (h *IoTHandler) EnableDevice(c *fiber.Ctx) error {
	deviceID := c.Params("id")
	enabled := c.QueryBool("enabled", true)

	err := h.manager.GetPlugin().EnableDevice(c.Context(), deviceID, enabled)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(fiber.Map{"message": "Device status updated successfully"})
}

func (h *IoTHandler) ListDeviceData(c *fiber.Ctx) error {
	deviceID := c.Params("id")
	limit, _ := strconv.Atoi(c.Query("limit", "100"))

	dataList, err := h.manager.GetPlugin().ListDeviceData(c.Context(), deviceID, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(dataList)
}

func (h *IoTHandler) GetFrontendResources(c *fiber.Ctx) error {
	resources, err := h.manager.GetPlugin().GetFrontendResources(c.Context(), "")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(resources)
}
