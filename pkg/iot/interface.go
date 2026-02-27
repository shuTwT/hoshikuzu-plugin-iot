package iot

import (
	"context"
	"fmt"
	"time"
)

type Product struct {
	ID             string
	Name           string
	ProductType    string
	Description    string
	Manufacturer   string
	Model          string
	Specifications map[string]interface{}
	Metadata       map[string]interface{}
	Enabled        bool
	CreatedAt      int64
	UpdatedAt      int64
}

type Device struct {
	ID          string
	Name        string
	DeviceType  string
	Protocol    string
	Endpoint    string
	Description string
	Status      string
	ProductID   string
	ProductKey  string
	DeviceKey   string
	Config      map[string]interface{}
	Metadata    map[string]interface{}
	Enabled     bool
	CreatedAt   int64
	UpdatedAt   int64
}

type DeviceData struct {
	ID         string
	DeviceID   string
	ProductKey string
	DeviceKey  string
	DataType   string
	Payload    map[string]interface{}
	Timestamp  int64
	RawPayload string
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
	RegisterDevice(ctx context.Context, name, deviceType, protocol, endpoint, description, productID string, config, metadata map[string]interface{}) (*Device, error)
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
