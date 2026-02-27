# Hoshikuzu Plugin IoT

基于 hashicorp/go-plugin 的 IoT 设备管理插件系统，支持产品管理、设备管理和设备数据采集。

## 功能特性

- 产品注册和管理
- 设备注册和管理
- 产品与设备关联
- MQTT 设备数据采集
- 支持多种 IoT 协议（MQTT、HTTP、CoAP、Modbus等）
- 设备启用/禁用控制
- 前端资源获取（bundle.js 和 style.css）
- 基于 gRPC 的高性能通信
- Ent ORM 数据持久化

## 目录结构

```
hoshikuzu-plugin-iot/
├── pkg/
│   ├── iot/             # IoT 核心逻辑
│   └── mqtt/            # MQTT 客户端
├── ent/                 # Ent ORM 实体定义
├── internal/
│   └── plugin/          # 插件包装器
├── ui/                  # 前端 UI
├── assets/              # 嵌入资源
├── main.go              # 插件主程序
└── embed.go             # 资源嵌入配置
```

## 快速开始

### 1. 安装依赖

```bash
make deps
```

### 2. 生成 Protobuf 代码

```bash
make proto
```

### 3. 构建插件

```bash
make build
```

### 4. 运行插件

```bash
./bin/iot-plugin \
  -data-dir ./data \
  -db-path ./data/iot.db \
  -mqtt-broker localhost \
  -mqtt-port 1883 \
  -mqtt-topic "/iot/#"
```

## MQTT 数据采集

插件启动后会自动连接到 MQTT broker 并订阅指定主题（默认 `/iot/#`）。

### Topic 格式

```
/iot/{productKey}/{deviceKey}
```

例如：
- `/iot/smart-home/temperature-sensor-01`
- `/iot/industrial/pressure-gauge-05`

### 数据格式

MQTT 消息载荷必须是 JSON 格式：

```json
{
  "temperature": 25.5,
  "humidity": 60.2,
  "timestamp": 1234567890
}
```

### 数据处理流程

1. 插件订阅 `/iot/#` 主题
2. 接收到消息后解析 topic 提取 `productKey` 和 `deviceKey`
3. 解析 JSON 载荷
4. 查找对应的设备，如果找到则更新设备状态为 `online`
5. 保存设备数据到数据库

## 命令行参数

### 基础参数

- `-data-dir`: 数据目录（默认: `./data`）
- `-db-path`: 数据库路径（默认: `./data/iot.db`）

### MQTT 参数

- `-mqtt-broker`: MQTT broker 地址（默认: `localhost`）
- `-mqtt-port`: MQTT broker 端口（默认: `1883`）
- `-mqtt-topic`: 订阅主题（默认: `/iot/#`）
- `-mqtt-user`: MQTT 用户名（可选）
- `-mqtt-pass`: MQTT 密码（可选）

## API 文档

插件通过 gRPC 提供以下接口：

### 产品管理

#### 注册产品

```go
RegisterProduct(ctx context.Context, name, productType, description, manufacturer, model string, specifications, metadata map[string]interface{}) (*Product, error)
```

#### 获取产品列表

```go
ListProducts(ctx context.Context, productType string) ([]*Product, error)
```

#### 获取单个产品

```go
GetProduct(ctx context.Context, productID string) (*Product, error)
```

#### 更新产品信息

```go
UpdateProduct(ctx context.Context, productID string, info map[string]interface{}) error
```

#### 删除产品

```go
DeleteProduct(ctx context.Context, productID string) error
```

#### 启用/禁用产品

```go
EnableProduct(ctx context.Context, productID string, enabled bool) error
```

### 设备管理

#### 注册设备

```go
RegisterDevice(ctx context.Context, name, deviceType, protocol, endpoint, description, productID string, config, metadata map[string]interface{}) (*Device, error)
```

#### 获取设备列表

```go
ListDevices(ctx context.Context, deviceType, status, productID string) ([]*Device, error)
```

#### 获取单个设备

```go
GetDevice(ctx context.Context, deviceID string) (*Device, error)
```

#### 更新设备信息

```go
UpdateDevice(ctx context.Context, deviceID string, info map[string]interface{}) error
```

#### 删除设备

```go
DeleteDevice(ctx context.Context, deviceID string) error
```

#### 启用/禁用设备

```go
EnableDevice(ctx context.Context, deviceID string, enabled bool) error
```

### 设备数据

#### 保存设备数据

```go
SaveDeviceData(ctx context.Context, productKey, deviceKey string, payload map[string]interface{}) (*DeviceData, error)
```

#### 获取设备数据

```go
GetDeviceData(ctx context.Context, dataID string) (*DeviceData, error)
```

#### 查询设备数据列表

```go
ListDeviceData(ctx context.Context, deviceID string, limit int) ([]*DeviceData, error)
```

### 前端资源

```go
GetFrontendResources(ctx context.Context, deviceID string) (map[string][]byte, error)
```

## 数据模型

### Product（产品）

- `id`: 产品唯一标识
- `name`: 产品名称
- `product_type`: 产品类型
- `description`: 产品描述
- `manufacturer`: 制造商
- `model`: 型号
- `specifications`: 产品规格（JSON）
- `metadata`: 产品元数据（JSON）
- `enabled`: 是否启用
- `created_at`: 创建时间
- `updated_at`: 更新时间

### Device（设备）

- `id`: 设备唯一标识
- `name`: 设备名称
- `device_type`: 设备类型
- `protocol`: 通信协议
- `endpoint`: 设备端点
- `description`: 设备描述
- `status`: 设备状态（offline/online）
- `product_id`: 关联产品ID
- `product_key`: 产品Key（用于MQTT）
- `device_key`: 设备Key（用于MQTT）
- `config`: 设备配置（JSON）
- `metadata`: 设备元数据（JSON）
- `enabled`: 是否启用
- `created_at`: 创建时间
- `updated_at`: 更新时间

### DeviceData（设备数据）

- `id`: 数据唯一标识
- `device_id`: 设备ID
- `product_key`: 产品Key
- `device_key`: 设备Key
- `data_type`: 数据类型（默认 telemetry）
- `payload`: 数据载荷（JSON）
- `timestamp`: 时间戳
- `raw_payload`: 原始数据

## 设备类型

- `sensor`: 传感器设备
- `actuator`: 执行器设备
- `gateway`: 网关设备

## 支持的协议

- `mqtt`: MQTT 协议
- `http`: HTTP/HTTPS 协议
- `coap`: CoAP 协议
- `modbus`: Modbus 协议
- `custom`: 自定义协议

## 数据库

使用 SQLite 数据库，通过 Ent ORM 管理。数据库文件默认位于 `./data/iot.db`。

## 前端开发

### 安装依赖

```bash
cd ui
pnpm install
```

### 开发模式

```bash
pnpm dev
```

### 构建生产版本

```bash
pnpm build
```

构建后的文件会输出到 `assets/console` 目录。

## 许可证

MIT License
