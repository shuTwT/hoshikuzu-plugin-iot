package iot

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-plugin"
	"google.golang.org/grpc"
	pb "github.com/shutwt/hoshikuzu-plugin-iot/pkg/iot/proto"
)

type IoTPluginWrapper struct {
	plugin.Plugin
	Impl IoTPlugin
}

func (p *IoTPluginWrapper) GRPCServer(broker *plugin.GRPCBroker, s *grpc.Server) error {
	pb.RegisterIoTServer(s, &GRPCServer{Impl: p.Impl})
	return nil
}

func (p *IoTPluginWrapper) GRPCClient(ctx context.Context, broker *plugin.GRPCBroker, c *grpc.ClientConn) (interface{}, error) {
	return &GRPCClient{client: pb.NewIoTClient(c)}, nil
}

type GRPCClient struct {
	client pb.IoTClient
}

// Product methods
func (c *GRPCClient) RegisterProduct(ctx context.Context, name, productType, description, manufacturer, model string, specifications, metadata map[string]interface{}) (*Product, error) {
	resp, err := c.client.RegisterProduct(ctx, &pb.RegisterProductRequest{
		Name:           name,
		ProductType:    productType,
		Description:    description,
		Manufacturer:   manufacturer,
		Model:          model,
		Specifications: convertMapToStringMap(specifications),
		Metadata:       convertMapToStringMap(metadata),
	})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf(resp.Error)
	}
	return protoToProduct(resp.Product), nil
}

func (c *GRPCClient) GetProduct(ctx context.Context, productID string) (*Product, error) {
	resp, err := c.client.GetProduct(ctx, &pb.GetProductRequest{ProductId: productID})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf(resp.Error)
	}
	return protoToProduct(resp.Product), nil
}

func (c *GRPCClient) ListProducts(ctx context.Context, productType string) ([]*Product, error) {
	resp, err := c.client.ListProducts(ctx, &pb.ListProductsRequest{ProductType: productType})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf(resp.Error)
	}

	products := make([]*Product, len(resp.Products))
	for i, p := range resp.Products {
		products[i] = protoToProduct(p)
	}
	return products, nil
}

func (c *GRPCClient) DeleteProduct(ctx context.Context, productID string) error {
	resp, err := c.client.DeleteProduct(ctx, &pb.DeleteProductRequest{ProductId: productID})
	if err != nil {
		return err
	}
	if resp.Error != "" {
		return fmt.Errorf(resp.Error)
	}
	return nil
}

func (c *GRPCClient) UpdateProduct(ctx context.Context, productID string, info map[string]interface{}) error {
	resp, err := c.client.UpdateProduct(ctx, &pb.UpdateProductRequest{
		ProductId:      productID,
		Name:           getString(info, "name"),
		Description:    getString(info, "description"),
		Specifications: convertMapToStringMap(getMap(info, "specifications")),
		Metadata:       convertMapToStringMap(getMap(info, "metadata")),
	})
	if err != nil {
		return err
	}
	if resp.Error != "" {
		return fmt.Errorf(resp.Error)
	}
	return nil
}

func (c *GRPCClient) EnableProduct(ctx context.Context, productID string, enabled bool) error {
	resp, err := c.client.EnableProduct(ctx, &pb.EnableProductRequest{
		ProductId: productID,
		Enabled:   enabled,
	})
	if err != nil {
		return err
	}
	if resp.Error != "" {
		return fmt.Errorf(resp.Error)
	}
	return nil
}

// Device methods
func (c *GRPCClient) RegisterDevice(ctx context.Context, name, deviceType, description, productID, productKey, deviceKey string, config, metadata map[string]interface{}) (*Device, error) {
	resp, err := c.client.RegisterDevice(ctx, &pb.RegisterDeviceRequest{
		Name:        name,
		DeviceType:  deviceType,
		Description: description,
		ProductId:   productID,
		ProductKey:  productKey,
		DeviceKey:   deviceKey,
		Config:      convertMapToStringMap(config),
		Metadata:    convertMapToStringMap(metadata),
	})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf(resp.Error)
	}
	return protoToDevice(resp.Device), nil
}

func (c *GRPCClient) GetDevice(ctx context.Context, deviceID string) (*Device, error) {
	resp, err := c.client.GetDevice(ctx, &pb.GetDeviceRequest{DeviceId: deviceID})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf(resp.Error)
	}
	return protoToDevice(resp.Device), nil
}

func (c *GRPCClient) ListDevices(ctx context.Context, deviceType, status, productID string) ([]*Device, error) {
	resp, err := c.client.ListDevices(ctx, &pb.ListDevicesRequest{
		DeviceType: deviceType,
		Status:     status,
		ProductId:  productID,
	})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf(resp.Error)
	}

	devices := make([]*Device, len(resp.Devices))
	for i, d := range resp.Devices {
		devices[i] = protoToDevice(d)
	}
	return devices, nil
}

func (c *GRPCClient) DeleteDevice(ctx context.Context, deviceID string) error {
	resp, err := c.client.DeleteDevice(ctx, &pb.DeleteDeviceRequest{DeviceId: deviceID})
	if err != nil {
		return err
	}
	if resp.Error != "" {
		return fmt.Errorf(resp.Error)
	}
	return nil
}

func (c *GRPCClient) UpdateDevice(ctx context.Context, deviceID string, info map[string]interface{}) error {
	resp, err := c.client.UpdateDevice(ctx, &pb.UpdateDeviceRequest{
		DeviceId:    deviceID,
		Name:        getString(info, "name"),
		Description: getString(info, "description"),
		Config:      convertMapToStringMap(getMap(info, "config")),
		Metadata:    convertMapToStringMap(getMap(info, "metadata")),
	})
	if err != nil {
		return err
	}
	if resp.Error != "" {
		return fmt.Errorf(resp.Error)
	}
	return nil
}

func (c *GRPCClient) EnableDevice(ctx context.Context, deviceID string, enabled bool) error {
	resp, err := c.client.EnableDevice(ctx, &pb.EnableDeviceRequest{
		DeviceId: deviceID,
		Enabled:  enabled,
	})
	if err != nil {
		return err
	}
	if resp.Error != "" {
		return fmt.Errorf(resp.Error)
	}
	return nil
}

func (c *GRPCClient) GetFrontendResources(ctx context.Context, deviceID string) (map[string][]byte, error) {
	resp, err := c.client.GetFrontendResources(ctx, &pb.GetFrontendResourcesRequest{DeviceId: deviceID})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf(resp.Error)
	}
	return resp.Resources, nil
}

// Device Data methods
func (c *GRPCClient) SaveDeviceData(ctx context.Context, productKey, deviceKey string, payload map[string]interface{}) (*DeviceData, error) {
	resp, err := c.client.SaveDeviceData(ctx, &pb.SaveDeviceDataRequest{
		ProductKey: productKey,
		DeviceKey:  deviceKey,
		Payload:    convertMapToStringMap(payload),
	})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf(resp.Error)
	}
	return protoToDeviceData(resp.Data), nil
}

func (c *GRPCClient) GetDeviceData(ctx context.Context, dataID string) (*DeviceData, error) {
	resp, err := c.client.GetDeviceData(ctx, &pb.GetDeviceDataRequest{DataId: dataID})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf(resp.Error)
	}
	return protoToDeviceData(resp.Data), nil
}

func (c *GRPCClient) ListDeviceData(ctx context.Context, deviceID string, limit int) ([]*DeviceData, error) {
	resp, err := c.client.ListDeviceData(ctx, &pb.ListDeviceDataRequest{
		DeviceId: deviceID,
		Limit:    int32(limit),
	})
	if err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf(resp.Error)
	}

	dataList := make([]*DeviceData, len(resp.DataList))
	for i, d := range resp.DataList {
		dataList[i] = protoToDeviceData(d)
	}
	return dataList, nil
}

type GRPCServer struct {
	pb.UnimplementedIoTServer
	Impl IoTPlugin
}

// Product methods
func (s *GRPCServer) RegisterProduct(ctx context.Context, req *pb.RegisterProductRequest) (*pb.RegisterProductResponse, error) {
	product, err := s.Impl.RegisterProduct(ctx, req.Name, req.ProductType, req.Description, req.Manufacturer, req.Model, convertStringMapToInterfaceMap(req.Specifications), convertStringMapToInterfaceMap(req.Metadata))
	if err != nil {
		return &pb.RegisterProductResponse{Error: err.Error()}, nil
	}
	return &pb.RegisterProductResponse{Product: productToProto(product)}, nil
}

func (s *GRPCServer) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.GetProductResponse, error) {
	product, err := s.Impl.GetProduct(ctx, req.ProductId)
	if err != nil {
		return &pb.GetProductResponse{Error: err.Error()}, nil
	}
	return &pb.GetProductResponse{Product: productToProto(product)}, nil
}

func (s *GRPCServer) ListProducts(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	products, err := s.Impl.ListProducts(ctx, req.ProductType)
	if err != nil {
		return &pb.ListProductsResponse{Error: err.Error()}, nil
	}

	protoProducts := make([]*pb.ProductInfo, len(products))
	for i, p := range products {
		protoProducts[i] = productToProto(p)
	}
	return &pb.ListProductsResponse{Products: protoProducts}, nil
}

func (s *GRPCServer) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.DeleteProductResponse, error) {
	err := s.Impl.DeleteProduct(ctx, req.ProductId)
	if err != nil {
		return &pb.DeleteProductResponse{Error: err.Error()}, nil
	}
	return &pb.DeleteProductResponse{}, nil
}

func (s *GRPCServer) UpdateProduct(ctx context.Context, req *pb.UpdateProductRequest) (*pb.UpdateProductResponse, error) {
	info := make(map[string]interface{})
	if req.Name != "" {
		info["name"] = req.Name
	}
	if req.Description != "" {
		info["description"] = req.Description
	}
	if len(req.Specifications) > 0 {
		info["specifications"] = convertStringMapToInterfaceMap(req.Specifications)
	}
	if len(req.Metadata) > 0 {
		info["metadata"] = convertStringMapToInterfaceMap(req.Metadata)
	}

	err := s.Impl.UpdateProduct(ctx, req.ProductId, info)
	if err != nil {
		return &pb.UpdateProductResponse{Error: err.Error()}, nil
	}
	return &pb.UpdateProductResponse{}, nil
}

func (s *GRPCServer) EnableProduct(ctx context.Context, req *pb.EnableProductRequest) (*pb.EnableProductResponse, error) {
	err := s.Impl.EnableProduct(ctx, req.ProductId, req.Enabled)
	if err != nil {
		return &pb.EnableProductResponse{Error: err.Error()}, nil
	}
	return &pb.EnableProductResponse{}, nil
}

// Device methods
func (s *GRPCServer) RegisterDevice(ctx context.Context, req *pb.RegisterDeviceRequest) (*pb.RegisterDeviceResponse, error) {
	device, err := s.Impl.RegisterDevice(ctx, req.Name, req.DeviceType, req.Description, req.ProductId, req.ProductKey, req.DeviceKey, convertStringMapToInterfaceMap(req.Config), convertStringMapToInterfaceMap(req.Metadata))
	if err != nil {
		return &pb.RegisterDeviceResponse{Error: err.Error()}, nil
	}
	return &pb.RegisterDeviceResponse{Device: deviceToProto(device)}, nil
}

func (s *GRPCServer) GetDevice(ctx context.Context, req *pb.GetDeviceRequest) (*pb.GetDeviceResponse, error) {
	device, err := s.Impl.GetDevice(ctx, req.DeviceId)
	if err != nil {
		return &pb.GetDeviceResponse{Error: err.Error()}, nil
	}
	return &pb.GetDeviceResponse{Device: deviceToProto(device)}, nil
}

func (s *GRPCServer) ListDevices(ctx context.Context, req *pb.ListDevicesRequest) (*pb.ListDevicesResponse, error) {
	devices, err := s.Impl.ListDevices(ctx, req.DeviceType, req.Status, req.ProductId)
	if err != nil {
		return &pb.ListDevicesResponse{Error: err.Error()}, nil
	}

	protoDevices := make([]*pb.DeviceInfo, len(devices))
	for i, d := range devices {
		protoDevices[i] = deviceToProto(d)
	}
	return &pb.ListDevicesResponse{Devices: protoDevices}, nil
}

func (s *GRPCServer) DeleteDevice(ctx context.Context, req *pb.DeleteDeviceRequest) (*pb.DeleteDeviceResponse, error) {
	err := s.Impl.DeleteDevice(ctx, req.DeviceId)
	if err != nil {
		return &pb.DeleteDeviceResponse{Error: err.Error()}, nil
	}
	return &pb.DeleteDeviceResponse{}, nil
}

func (s *GRPCServer) UpdateDevice(ctx context.Context, req *pb.UpdateDeviceRequest) (*pb.UpdateDeviceResponse, error) {
	info := make(map[string]interface{})
	if req.Name != "" {
		info["name"] = req.Name
	}
	if req.Description != "" {
		info["description"] = req.Description
	}
	if len(req.Config) > 0 {
		info["config"] = convertStringMapToInterfaceMap(req.Config)
	}
	if len(req.Metadata) > 0 {
		info["metadata"] = convertStringMapToInterfaceMap(req.Metadata)
	}

	err := s.Impl.UpdateDevice(ctx, req.DeviceId, info)
	if err != nil {
		return &pb.UpdateDeviceResponse{Error: err.Error()}, nil
	}
	return &pb.UpdateDeviceResponse{}, nil
}

func (s *GRPCServer) EnableDevice(ctx context.Context, req *pb.EnableDeviceRequest) (*pb.EnableDeviceResponse, error) {
	err := s.Impl.EnableDevice(ctx, req.DeviceId, req.Enabled)
	if err != nil {
		return &pb.EnableDeviceResponse{Error: err.Error()}, nil
	}
	return &pb.EnableDeviceResponse{}, nil
}

func (s *GRPCServer) GetFrontendResources(ctx context.Context, req *pb.GetFrontendResourcesRequest) (*pb.GetFrontendResourcesResponse, error) {
	resources, err := s.Impl.GetFrontendResources(ctx, req.DeviceId)
	if err != nil {
		return &pb.GetFrontendResourcesResponse{Error: err.Error()}, nil
	}
	return &pb.GetFrontendResourcesResponse{Resources: resources}, nil
}

// Device Data methods
func (s *GRPCServer) SaveDeviceData(ctx context.Context, req *pb.SaveDeviceDataRequest) (*pb.SaveDeviceDataResponse, error) {
	data, err := s.Impl.SaveDeviceData(ctx, req.ProductKey, req.DeviceKey, convertStringMapToInterfaceMap(req.Payload))
	if err != nil {
		return &pb.SaveDeviceDataResponse{Error: err.Error()}, nil
	}
	return &pb.SaveDeviceDataResponse{Data: deviceDataToProto(data)}, nil
}

func (s *GRPCServer) GetDeviceData(ctx context.Context, req *pb.GetDeviceDataRequest) (*pb.GetDeviceDataResponse, error) {
	data, err := s.Impl.GetDeviceData(ctx, req.DataId)
	if err != nil {
		return &pb.GetDeviceDataResponse{Error: err.Error()}, nil
	}
	return &pb.GetDeviceDataResponse{Data: deviceDataToProto(data)}, nil
}

func (s *GRPCServer) ListDeviceData(ctx context.Context, req *pb.ListDeviceDataRequest) (*pb.ListDeviceDataResponse, error) {
	dataList, err := s.Impl.ListDeviceData(ctx, req.DeviceId, int(req.Limit))
	if err != nil {
		return &pb.ListDeviceDataResponse{Error: err.Error()}, nil
	}

	protoDataList := make([]*pb.DeviceDataInfo, len(dataList))
	for i, d := range dataList {
		protoDataList[i] = deviceDataToProto(d)
	}
	return &pb.ListDeviceDataResponse{DataList: protoDataList}, nil
}

// Helper functions
func convertMapToStringMap(m map[string]interface{}) map[string]string {
	result := make(map[string]string)
	for k, v := range m {
		result[k] = fmt.Sprintf("%v", v)
	}
	return result
}

func convertStringMapToInterfaceMap(m map[string]string) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range m {
		result[k] = v
	}
	return result
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		return fmt.Sprintf("%v", v)
	}
	return ""
}

func getMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key]; ok {
		if m2, ok := v.(map[string]interface{}); ok {
			return m2
		}
	}
	return nil
}

func protoToProduct(p *pb.ProductInfo) *Product {
	if p == nil {
		return nil
	}
	return &Product{
		ID:             p.Id,
		Name:           p.Name,
		ProductType:    p.ProductType,
		Description:    p.Description,
		Manufacturer:   p.Manufacturer,
		Model:          p.Model,
		Specifications: convertStringMapToInterfaceMap(p.Specifications),
		Metadata:       convertStringMapToInterfaceMap(p.Metadata),
		Enabled:        p.Enabled,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}

func productToProto(p *Product) *pb.ProductInfo {
	if p == nil {
		return nil
	}
	return &pb.ProductInfo{
		Id:             p.ID,
		Name:           p.Name,
		ProductType:    p.ProductType,
		Description:    p.Description,
		Manufacturer:   p.Manufacturer,
		Model:          p.Model,
		Specifications: convertMapToStringMap(p.Specifications),
		Metadata:       convertMapToStringMap(p.Metadata),
		Enabled:        p.Enabled,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}

func protoToDevice(d *pb.DeviceInfo) *Device {
	if d == nil {
		return nil
	}
	return &Device{
		ID:          d.Id,
		Name:        d.Name,
		DeviceType:  d.DeviceType,
		Description: d.Description,
		Status:      d.Status,
		ProductID:   d.ProductId,
		ProductKey:  d.ProductKey,
		DeviceKey:   d.DeviceKey,
		Config:      convertStringMapToInterfaceMap(d.Config),
		Metadata:    convertStringMapToInterfaceMap(d.Metadata),
		Enabled:     d.Enabled,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func deviceToProto(d *Device) *pb.DeviceInfo {
	if d == nil {
		return nil
	}
	return &pb.DeviceInfo{
		Id:          d.ID,
		Name:        d.Name,
		DeviceType:  d.DeviceType,
		Description: d.Description,
		Status:      d.Status,
		ProductId:   d.ProductID,
		ProductKey:  d.ProductKey,
		DeviceKey:   d.DeviceKey,
		Config:      convertMapToStringMap(d.Config),
		Metadata:    convertMapToStringMap(d.Metadata),
		Enabled:     d.Enabled,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

func protoToDeviceData(d *pb.DeviceDataInfo) *DeviceData {
	if d == nil {
		return nil
	}
	return &DeviceData{
		ID:         d.Id,
		DeviceID:   d.DeviceId,
		ProductKey: d.ProductKey,
		DeviceKey:  d.DeviceKey,
		DataType:   d.DataType,
		Payload:    convertStringMapToInterfaceMap(d.Payload),
		Timestamp:  d.Timestamp,
		RawPayload: d.RawPayload,
	}
}

func deviceDataToProto(d *DeviceData) *pb.DeviceDataInfo {
	if d == nil {
		return nil
	}
	return &pb.DeviceDataInfo{
		Id:         d.ID,
		DeviceId:   d.DeviceID,
		ProductKey: d.ProductKey,
		DeviceKey:  d.DeviceKey,
		DataType:   d.DataType,
		Payload:    convertMapToStringMap(d.Payload),
		Timestamp:  d.Timestamp,
		RawPayload: d.RawPayload,
	}
}
