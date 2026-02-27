# Hoshikuzu Plugin IoT

基于 hashicorp/go-plugin 的 IoT 设备管理插件系统，支持产品管理、设备管理和设备数据采集。

## 功能特性

- 产品注册和管理
- 设备注册和管理
- 产品与设备关联
- MQTT 设备数据采集
- 支持多种 IoT 协议（MQTT、HTTP、CoAP、Modbus等）
- 设备启用/禁用控制
- 现代化 Web 管理界面
- 基于 gRPC 的高性能通信
- Ent ORM 数据持久化

## 目录结构

```
hoshikuzu-plugin-iot/
├── cmd/
│   ├── plugin/          # 插件主程序
│   │   ├── main.go
│   │   └── assets/      # 嵌入的前端资源
│   └── host/            # 宿主程序
│       └── main.go
├── pkg/
│   ├── iot/             # IoT 核心逻辑
│   ├── mqtt/            # MQTT 客户端
│   ├── host/            # 插件管理器
│   └── fiber/           # HTTP 处理器
├── ent/                 # Ent ORM 实体定义
├── internal/
│   └── plugin/          # 插件包装器
├── ui/                  # 前端 UI (Vue 3 + TypeScript)
└── Makefile
```

## 快速开始

### 1. 安装依赖

```bash
make deps
```

### 2. 构建前端

```bash
cd ui
pnpm install
pnpm build
```

### 3. 构建插件和宿主程序

```bash
make build
```

### 4. 运行宿主程序

```bash
./bin/iot-host
```

宿主程序将自动启动插件，并提供 Web 界面和 REST API。

## 运行模式

### 插件模式

插件是一个独立的进程，通过 gRPC 与宿主程序通信：

```bash
./bin/iot-plugin \
  -data-dir ./data \
  -db-path ./data/iot.db \
  -mqtt-broker localhost \
  -mqtt-port 1883 \
  -mqtt-topic "/iot/#"
```

### 宿主模式

宿主程序管理插件的生命周期，并提供 HTTP API：

```bash
./bin/iot-host
```

## Web 管理界面

访问 `http://localhost:3001` 即可使用 Web 管理界面。

### 功能模块

#### 产品管理
- 创建、编辑、删除产品
- 产品类型筛选（传感器、执行器、网关、控制器）
- 产品启用/禁用控制
- 产品规格和元数据管理

#### 设备管理
- 创建、编辑、删除设备
- 设备类型筛选（传感器、执行器、网关）
- 设备状态筛选（在线、离线）
- 产品关联管理
- Product Key 和 Device Key 配置（用于 MQTT）
- 设备数据查看
- 设备启用/禁用控制

## MQTT 数据采集

插件启动后会自动连接到 MQTT broker 并订阅指定主题（默认 `/iot/#`）。

### Topic 格式

```
/iot/{productKey}/{deviceKey}
```

### 数据格式

MQTT 消息载荷必须是 JSON 格式：

```json
{
  "temperature": 25.5,
  "humidity": 60.2,
  "timestamp": 1234567890
}
```

## 命令行参数

### 插件参数

- `-data-dir`: 数据目录（默认: `./data`）
- `-db-path`: 数据库路径（默认: `./data/iot.db`）
- `-mqtt-broker`: MQTT broker 地址（默认: `localhost`）
- `-mqtt-port`: MQTT broker 端口（默认: `1883`）
- `-mqtt-topic`: 订阅主题（默认: `/iot/#`）
- `-mqtt-user`: MQTT 用户名（可选）
- `-mqtt-pass`: MQTT 密码（可选）

### 宿主参数

- `IOT_PLUGIN_PATH`: 插件路径环境变量（默认: `./bin/iot-plugin`）

## API 文档

### 产品管理 API

- `POST /api/v1/iot/products` - 创建产品
- `GET /api/v1/iot/products` - 获取产品列表
- `GET /api/v1/iot/products/:id` - 获取单个产品
- `PUT /api/v1/iot/products/:id` - 更新产品
- `DELETE /api/v1/iot/products/:id` - 删除产品
- `PUT /api/v1/iot/products/:id/enable` - 启用/禁用产品

### 设备管理 API

- `POST /api/v1/iot/devices` - 创建设备
- `GET /api/v1/iot/devices` - 获取设备列表
- `GET /api/v1/iot/devices/:id` - 获取单个设备
- `PUT /api/v1/iot/devices/:id` - 更新设备
- `DELETE /api/v1/iot/devices/:id` - 删除设备
- `PUT /api/v1/iot/devices/:id/enable` - 启用/禁用设备
- `GET /api/v1/iot/devices/:id/data` - 获取设备数据

## 开发

### 前端开发

```bash
cd ui
pnpm dev
```

### 后端开发

```bash
make run-plugin  # 运行插件
make run-host    # 运行宿主程序
```

## 许可证

MIT License
