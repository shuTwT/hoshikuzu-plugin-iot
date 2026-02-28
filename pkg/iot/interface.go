package iot

import (
	"context"
	"fmt"
	"time"
)

type Product struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	ProductType    string                 `json:"product_type"`
	Description    string                 `json:"description"`
	Manufacturer   string                 `json:"manufacturer"`
	Model          string                 `json:"model"`
	Specifications map[string]interface{} `json:"specifications"`
	Metadata       map[string]interface{} `json:"metadata"`
	Enabled        bool                   `json:"enabled"`
	CreatedAt      int64                  `json:"created_at"`
	UpdatedAt      int64                  `json:"updated_at"`
}

type Device struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	DeviceType  string                 `json:"device_type"`
	Description string                 `json:"description"`
	Status      string                 `json:"status"`
	ProductID   string                 `json:"product_id"`
	ProductKey  string                 `json:"product_key"`
	DeviceKey   string                 `json:"device_key"`
	Config      map[string]interface{} `json:"config"`
	Metadata    map[string]interface{} `json:"metadata"`
	Enabled     bool                   `json:"enabled"`
	CreatedAt   int64                  `json:"created_at"`
	UpdatedAt   int64                  `json:"updated_at"`
}

type DeviceData struct {
	ID         string                 `json:"id"`
	DeviceID   string                 `json:"device_id"`
	ProductKey string                 `json:"product_key"`
	DeviceKey  string                 `json:"device_key"`
	DataType   string                 `json:"data_type"`
	Payload    map[string]interface{} `json:"payload"`
	Timestamp  int64                  `json:"timestamp"`
	RawPayload string                 `json:"raw_payload"`
}

type IoTPlugin interface {
	// Product management
	RegisterProduct(ctx context.Context, name, productType, description, manufacturer, model string, specifications, metadata map[string]interface{}) (*Product, error)
	GetProduct(ctx context.Context, productID string) (*Product, error)
	ListProducts(ctx context.Context, productType string) ([]*Product, error)
	DeleteProduct(ctx context.Context, productID string) error
	UpdateProduct(ctx context.Context, productID string, info map[string]interface{}) error
	EnableProduct(ctx context.Context, productID string, enabled bool) error

	// Device management
	RegisterDevice(ctx context.Context, name, deviceType, description, productID, productKey, deviceKey string, config, metadata map[string]interface{}) (*Device, error)
	GetDevice(ctx context.Context, deviceID string) (*Device, error)
	ListDevices(ctx context.Context, deviceType, status, productID string) ([]*Device, error)
	DeleteDevice(ctx context.Context, deviceID string) error
	UpdateDevice(ctx context.Context, deviceID string, info map[string]interface{}) error
	EnableDevice(ctx context.Context, deviceID string, enabled bool) error

	// Device data
	SaveDeviceData(ctx context.Context, productKey, deviceKey string, payload map[string]interface{}) (*DeviceData, error)
	GetDeviceData(ctx context.Context, dataID string) (*DeviceData, error)
	ListDeviceData(ctx context.Context, deviceID string, limit int) ([]*DeviceData, error)

	// Frontend resources
	GetFrontendResources(ctx context.Context, deviceID string) (map[string][]byte, error)
}

type Storage interface {
	// Product storage
	SaveProduct(ctx context.Context, product *Product) error
	GetProduct(ctx context.Context, productID string) (*Product, error)
	ListProducts(ctx context.Context, productType string) ([]*Product, error)
	DeleteProduct(ctx context.Context, productID string) error
	UpdateProduct(ctx context.Context, productID string, info map[string]interface{}) error

	// Device storage
	SaveDevice(ctx context.Context, device *Device) error
	GetDevice(ctx context.Context, deviceID string) (*Device, error)
	GetDeviceByKeys(ctx context.Context, productKey, deviceKey string) (*Device, error)
	ListDevices(ctx context.Context, deviceType, status, productID string) ([]*Device, error)
	DeleteDevice(ctx context.Context, deviceID string) error
	UpdateDevice(ctx context.Context, deviceID string, info map[string]interface{}) error

	// Device data storage
	SaveDeviceData(ctx context.Context, data *DeviceData) error
	GetDeviceData(ctx context.Context, dataID string) (*DeviceData, error)
	ListDeviceData(ctx context.Context, deviceID string, limit int) ([]*DeviceData, error)
}

type EmbedFS interface {
	GetFile(path string) ([]byte, error)
	ListFiles() ([]string, error)
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
