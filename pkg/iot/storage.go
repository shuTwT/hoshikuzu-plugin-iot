package iot

import (
	"context"

	"github.com/shutwt/hoshikuzu-plugin-iot/ent"
	"github.com/shutwt/hoshikuzu-plugin-iot/ent/device"
	"github.com/shutwt/hoshikuzu-plugin-iot/ent/devicedata"
	"github.com/shutwt/hoshikuzu-plugin-iot/ent/product"
)

type EntStorage struct {
	client *ent.Client
}

func NewEntStorage(client *ent.Client) *EntStorage {
	return &EntStorage{client: client}
}

// Product storage methods
func (s *EntStorage) SaveProduct(ctx context.Context, p *Product) error {
	_, err := s.client.Product.Create().
		SetID(p.ID).
		SetName(p.Name).
		SetProductType(p.ProductType).
		SetNillableDescription(&p.Description).
		SetNillableManufacturer(&p.Manufacturer).
		SetNillableModel(&p.Model).
		SetSpecifications(p.Specifications).
		SetMetadata(p.Metadata).
		SetEnabled(p.Enabled).
		SetCreatedAt(p.CreatedAt).
		SetUpdatedAt(p.UpdatedAt).
		Save(ctx)
	return err
}

func (s *EntStorage) GetProduct(ctx context.Context, productID string) (*Product, error) {
	p, err := s.client.Product.Query().
		Where(product.ID(productID)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return &Product{
		ID:             p.ID,
		Name:           p.Name,
		ProductType:    p.ProductType,
		Description:    p.Description,
		Manufacturer:   p.Manufacturer,
		Model:          p.Model,
		Specifications: p.Specifications,
		Metadata:       p.Metadata,
		Enabled:        p.Enabled,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}, nil
}

func (s *EntStorage) ListProducts(ctx context.Context, productType string) ([]*Product, error) {
	query := s.client.Product.Query()

	if productType != "" {
		query = query.Where(product.ProductType(productType))
	}

	products, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*Product, len(products))
	for i, p := range products {
		result[i] = &Product{
			ID:             p.ID,
			Name:           p.Name,
			ProductType:    p.ProductType,
			Description:    p.Description,
			Manufacturer:   p.Manufacturer,
			Model:          p.Model,
			Specifications: p.Specifications,
			Metadata:       p.Metadata,
			Enabled:        p.Enabled,
			CreatedAt:      p.CreatedAt,
			UpdatedAt:      p.UpdatedAt,
		}
	}
	return result, nil
}

func (s *EntStorage) DeleteProduct(ctx context.Context, productID string) error {
	_, err := s.client.Product.Delete().
		Where(product.ID(productID)).
		Exec(ctx)
	return err
}

func (s *EntStorage) UpdateProduct(ctx context.Context, productID string, info map[string]interface{}) error {
	update := s.client.Product.Update().
		Where(product.ID(productID))

	if name, ok := info["name"].(string); ok {
		update = update.SetName(name)
	}
	if description, ok := info["description"].(string); ok {
		update = update.SetDescription(description)
	}
	if specifications, ok := info["specifications"].(map[string]interface{}); ok {
		update = update.SetSpecifications(specifications)
	}
	if metadata, ok := info["metadata"].(map[string]interface{}); ok {
		update = update.SetMetadata(metadata)
	}
	if enabled, ok := info["enabled"].(bool); ok {
		update = update.SetEnabled(enabled)
	}
	if updatedAt, ok := info["updatedAt"].(int64); ok {
		update = update.SetUpdatedAt(updatedAt)
	}

	_, err := update.Save(ctx)
	return err
}

// Device storage methods
func (s *EntStorage) SaveDevice(ctx context.Context, d *Device) error {
	_, err := s.client.Device.Create().
		SetID(d.ID).
		SetName(d.Name).
		SetDeviceType(d.DeviceType).
		SetProtocol(d.Protocol).
		SetEndpoint(d.Endpoint).
		SetNillableDescription(&d.Description).
		SetStatus(d.Status).
		SetNillableProductID(&d.ProductID).
		SetNillableProductKey(&d.ProductKey).
		SetNillableDeviceKey(&d.DeviceKey).
		SetConfig(d.Config).
		SetMetadata(d.Metadata).
		SetEnabled(d.Enabled).
		SetCreatedAt(d.CreatedAt).
		SetUpdatedAt(d.UpdatedAt).
		Save(ctx)
	return err
}

func (s *EntStorage) GetDevice(ctx context.Context, deviceID string) (*Device, error) {
	d, err := s.client.Device.Query().
		Where(device.ID(deviceID)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return &Device{
		ID:          d.ID,
		Name:        d.Name,
		DeviceType:  d.DeviceType,
		Protocol:    d.Protocol,
		Endpoint:    d.Endpoint,
		Description: d.Description,
		Status:      d.Status,
		ProductID:   d.ProductID,
		ProductKey:  d.ProductKey,
		DeviceKey:   d.DeviceKey,
		Config:      d.Config,
		Metadata:    d.Metadata,
		Enabled:     d.Enabled,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}, nil
}

func (s *EntStorage) GetDeviceByKeys(ctx context.Context, productKey, deviceKey string) (*Device, error) {
	d, err := s.client.Device.Query().
		Where(
			device.ProductKey(productKey),
			device.DeviceKey(deviceKey),
		).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return &Device{
		ID:          d.ID,
		Name:        d.Name,
		DeviceType:  d.DeviceType,
		Protocol:    d.Protocol,
		Endpoint:    d.Endpoint,
		Description: d.Description,
		Status:      d.Status,
		ProductID:   d.ProductID,
		ProductKey:  d.ProductKey,
		DeviceKey:   d.DeviceKey,
		Config:      d.Config,
		Metadata:    d.Metadata,
		Enabled:     d.Enabled,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}, nil
}

func (s *EntStorage) ListDevices(ctx context.Context, deviceType, status, productID string) ([]*Device, error) {
	query := s.client.Device.Query()

	if deviceType != "" {
		query = query.Where(device.DeviceType(deviceType))
	}
	if status != "" {
		query = query.Where(device.Status(status))
	}
	if productID != "" {
		query = query.Where(device.ProductID(productID))
	}

	devices, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*Device, len(devices))
	for i, d := range devices {
		result[i] = &Device{
			ID:          d.ID,
			Name:        d.Name,
			DeviceType:  d.DeviceType,
			Protocol:    d.Protocol,
			Endpoint:    d.Endpoint,
			Description: d.Description,
			Status:      d.Status,
			ProductID:   d.ProductID,
			ProductKey:  d.ProductKey,
			DeviceKey:   d.DeviceKey,
			Config:      d.Config,
			Metadata:    d.Metadata,
			Enabled:     d.Enabled,
			CreatedAt:   d.CreatedAt,
			UpdatedAt:   d.UpdatedAt,
		}
	}
	return result, nil
}

func (s *EntStorage) DeleteDevice(ctx context.Context, deviceID string) error {
	_, err := s.client.Device.Delete().
		Where(device.ID(deviceID)).
		Exec(ctx)
	return err
}

func (s *EntStorage) UpdateDevice(ctx context.Context, deviceID string, info map[string]interface{}) error {
	update := s.client.Device.Update().
		Where(device.ID(deviceID))

	if name, ok := info["name"].(string); ok {
		update = update.SetName(name)
	}
	if description, ok := info["description"].(string); ok {
		update = update.SetDescription(description)
	}
	if config, ok := info["config"].(map[string]interface{}); ok {
		update = update.SetConfig(config)
	}
	if metadata, ok := info["metadata"].(map[string]interface{}); ok {
		update = update.SetMetadata(metadata)
	}
	if enabled, ok := info["enabled"].(bool); ok {
		update = update.SetEnabled(enabled)
	}
	if status, ok := info["status"].(string); ok {
		update = update.SetStatus(status)
	}
	if updatedAt, ok := info["updatedAt"].(int64); ok {
		update = update.SetUpdatedAt(updatedAt)
	}

	_, err := update.Save(ctx)
	return err
}

// DeviceData storage methods
func (s *EntStorage) SaveDeviceData(ctx context.Context, d *DeviceData) error {
	_, err := s.client.DeviceData.Create().
		SetID(d.ID).
		SetDeviceID(d.DeviceID).
		SetProductKey(d.ProductKey).
		SetDeviceKey(d.DeviceKey).
		SetDataType(d.DataType).
		SetPayload(d.Payload).
		SetTimestamp(d.Timestamp).
		SetNillableRawPayload(&d.RawPayload).
		Save(ctx)
	return err
}

func (s *EntStorage) GetDeviceData(ctx context.Context, dataID string) (*DeviceData, error) {
	d, err := s.client.DeviceData.Query().
		Where(devicedata.ID(dataID)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return &DeviceData{
		ID:         d.ID,
		DeviceID:   d.DeviceID,
		ProductKey: d.ProductKey,
		DeviceKey:  d.DeviceKey,
		DataType:   d.DataType,
		Payload:    d.Payload,
		Timestamp:  d.Timestamp,
		RawPayload: d.RawPayload,
	}, nil
}

func (s *EntStorage) ListDeviceData(ctx context.Context, deviceID string, limit int) ([]*DeviceData, error) {
	query := s.client.DeviceData.Query().
		Where(devicedata.DeviceID(deviceID)).
		Order(devicedata.ByTimestamp()).
		Limit(limit)

	dataList, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*DeviceData, len(dataList))
	for i, d := range dataList {
		result[i] = &DeviceData{
			ID:         d.ID,
			DeviceID:   d.DeviceID,
			ProductKey: d.ProductKey,
			DeviceKey:  d.DeviceKey,
			DataType:   d.DataType,
			Payload:    d.Payload,
			Timestamp:  d.Timestamp,
			RawPayload: d.RawPayload,
		}
	}
	return result, nil
}
