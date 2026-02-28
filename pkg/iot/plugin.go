package iot

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-hclog"
)

type IoTPluginImpl struct {
	logger  hclog.Logger
	dataDir string
	storage Storage
	embedFS EmbedFS
}

func NewIoTPluginImpl(logger hclog.Logger, dataDir string, storage Storage, embedFS EmbedFS) *IoTPluginImpl {
	return &IoTPluginImpl{
		logger:  logger,
		dataDir: dataDir,
		storage: storage,
		embedFS: embedFS,
	}
}

// Product management
func (p *IoTPluginImpl) RegisterProduct(ctx context.Context, name, productType, description, manufacturer, model string, specifications, metadata map[string]interface{}) (*Product, error) {
	product := &Product{
		ID:             generateID(),
		Name:           name,
		ProductType:    productType,
		Description:    description,
		Manufacturer:   manufacturer,
		Model:          model,
		Specifications: specifications,
		Metadata:       metadata,
		Enabled:        true,
		CreatedAt:      time.Now().Unix(),
		UpdatedAt:      time.Now().Unix(),
	}

	if err := p.storage.SaveProduct(ctx, product); err != nil {
		return nil, fmt.Errorf("failed to save product: %w", err)
	}

	p.logger.Info("Product registered successfully", "product_id", product.ID, "name", name, "type", productType)
	return product, nil
}

func (p *IoTPluginImpl) GetProduct(ctx context.Context, productID string) (*Product, error) {
	return p.storage.GetProduct(ctx, productID)
}

func (p *IoTPluginImpl) ListProducts(ctx context.Context, productType string) ([]*Product, error) {
	return p.storage.ListProducts(ctx, productType)
}

func (p *IoTPluginImpl) DeleteProduct(ctx context.Context, productID string) error {
	if err := p.storage.DeleteProduct(ctx, productID); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	p.logger.Info("Product deleted successfully", "product_id", productID)
	return nil
}

func (p *IoTPluginImpl) UpdateProduct(ctx context.Context, productID string, info map[string]interface{}) error {
	info["updatedAt"] = time.Now().Unix()
	return p.storage.UpdateProduct(ctx, productID, info)
}

func (p *IoTPluginImpl) EnableProduct(ctx context.Context, productID string, enabled bool) error {
	return p.storage.UpdateProduct(ctx, productID, map[string]interface{}{
		"enabled":   enabled,
		"updatedAt": time.Now().Unix(),
	})
}

// Device management
func (p *IoTPluginImpl) RegisterDevice(ctx context.Context, name, deviceType, description, productID, productKey, deviceKey string, config, metadata map[string]interface{}) (*Device, error) {
	device := &Device{
		ID:          generateID(),
		Name:        name,
		DeviceType:  deviceType,
		Description: description,
		Status:      "offline",
		ProductID:   productID,
		ProductKey:  productKey,
		DeviceKey:   deviceKey,
		Config:      config,
		Metadata:    metadata,
		Enabled:     false,
		CreatedAt:   time.Now().Unix(),
		UpdatedAt:   time.Now().Unix(),
	}

	if err := p.storage.SaveDevice(ctx, device); err != nil {
		return nil, fmt.Errorf("failed to save device: %w", err)
	}

	p.logger.Info("Device registered successfully", "device_id", device.ID, "name", name, "type", deviceType)
	return device, nil
}

func (p *IoTPluginImpl) GetDevice(ctx context.Context, deviceID string) (*Device, error) {
	return p.storage.GetDevice(ctx, deviceID)
}

func (p *IoTPluginImpl) ListDevices(ctx context.Context, deviceType, status, productID string) ([]*Device, error) {
	return p.storage.ListDevices(ctx, deviceType, status, productID)
}

func (p *IoTPluginImpl) DeleteDevice(ctx context.Context, deviceID string) error {
	if err := p.storage.DeleteDevice(ctx, deviceID); err != nil {
		return fmt.Errorf("failed to delete device: %w", err)
	}

	p.logger.Info("Device deleted successfully", "device_id", deviceID)
	return nil
}

func (p *IoTPluginImpl) UpdateDevice(ctx context.Context, deviceID string, info map[string]interface{}) error {
	info["updatedAt"] = time.Now().Unix()
	return p.storage.UpdateDevice(ctx, deviceID, info)
}

func (p *IoTPluginImpl) EnableDevice(ctx context.Context, deviceID string, enabled bool) error {
	return p.storage.UpdateDevice(ctx, deviceID, map[string]interface{}{
		"enabled":   enabled,
		"updatedAt": time.Now().Unix(),
	})
}

// Device data management
func (p *IoTPluginImpl) SaveDeviceData(ctx context.Context, productKey, deviceKey string, payload map[string]interface{}) (*DeviceData, error) {
	var deviceID string
	
	device, err := p.storage.GetDeviceByKeys(ctx, productKey, deviceKey)
	if err == nil {
		deviceID = device.ID
		p.storage.UpdateDevice(ctx, deviceID, map[string]interface{}{
			"status":    "online",
			"updatedAt": time.Now().Unix(),
		})
	}

	data := &DeviceData{
		ID:         generateID(),
		DeviceID:   deviceID,
		ProductKey: productKey,
		DeviceKey:  deviceKey,
		DataType:   "telemetry",
		Payload:    payload,
		Timestamp:  time.Now().Unix(),
	}

	if err := p.storage.SaveDeviceData(ctx, data); err != nil {
		return nil, fmt.Errorf("failed to save device data: %w", err)
	}

	p.logger.Info("Device data saved successfully", "data_id", data.ID, "product_key", productKey, "device_key", deviceKey)
	return data, nil
}

func (p *IoTPluginImpl) GetDeviceData(ctx context.Context, dataID string) (*DeviceData, error) {
	return p.storage.GetDeviceData(ctx, dataID)
}

func (p *IoTPluginImpl) ListDeviceData(ctx context.Context, deviceID string, limit int) ([]*DeviceData, error) {
	return p.storage.ListDeviceData(ctx, deviceID, limit)
}

func (p *IoTPluginImpl) GetFrontendResources(ctx context.Context, deviceID string) (map[string][]byte, error) {
	resources := make(map[string][]byte)

	files, err := p.embedFS.ListFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to list embedded files: %w", err)
	}

	for _, file := range files {
		content, err := p.embedFS.GetFile(file)
		if err != nil {
			p.logger.Warn("Failed to get embedded file", "file", file, "error", err)
			continue
		}
		resources[file] = content
	}

	if len(resources) == 0 {
		bundle, err := p.embedFS.GetFile("bundle.js")
		if err == nil {
			resources["bundle.js"] = bundle
		}

		style, err := p.embedFS.GetFile("style.css")
		if err == nil {
			resources["style.css"] = style
		}
	}

	return resources, nil
}
