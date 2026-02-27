package main

import (
	"context"
	"embed"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	iotplugin "github.com/shutwt/hoshikuzu-plugin-iot/internal/plugin"
	"github.com/shutwt/hoshikuzu-plugin-iot/pkg/iot"
	mqttclient "github.com/shutwt/hoshikuzu-plugin-iot/pkg/mqtt"
	_ "github.com/mattn/go-sqlite3"
)

var (
	dataDir    = flag.String("data-dir", "./data", "Data directory for storing IoT data")
	dbPath     = flag.String("db-path", "./data/iot.db", "Path to SQLite database")
	mqttBroker = flag.String("mqtt-broker", "localhost", "MQTT broker address")
	mqttPort   = flag.Int("mqtt-port", 1883, "MQTT broker port")
	mqttTopic  = flag.String("mqtt-topic", "/iot/#", "MQTT topic to subscribe")
	mqttUser   = flag.String("mqtt-user", "", "MQTT username")
	mqttPass   = flag.String("mqtt-pass", "", "MQTT password")
)

//go:embed assets/console/*
var assetsFS embed.FS

func main() {
	flag.Parse()

	logger := hclog.New(&hclog.LoggerOptions{
		Name:  "iot-plugin",
		Level: hclog.Info,
	})

	if err := os.MkdirAll(*dataDir, 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	pluginImpl, err := iotplugin.NewIoTPlugin(*dataDir, *dbPath, logger, assetsFS)
	if err != nil {
		log.Fatalf("Failed to create plugin: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mqttConfig := mqttclient.Config{
		Broker:   *mqttBroker,
		Port:     *mqttPort,
		ClientID: "hoshikuzu-iot-plugin",
		Username: *mqttUser,
		Password: *mqttPass,
		Topic:    *mqttTopic,
	}

	mqttClient := mqttclient.NewClient(mqttConfig, logger)

	dataHandler := func(ctx context.Context, productKey, deviceKey string, payload map[string]interface{}) error {
		_, err := pluginImpl.GetImpl().SaveDeviceData(ctx, productKey, deviceKey, payload)
		return err
	}

	if err := mqttClient.Connect(ctx, dataHandler); err != nil {
		logger.Error("Failed to connect to MQTT broker", "error", err)
	} else {
		defer mqttClient.Disconnect()
	}

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		cancel()
	}()

	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: plugin.HandshakeConfig{
			ProtocolVersion:  1,
			MagicCookieKey:   "IOT_PLUGIN",
			MagicCookieValue: "iot-plugin-secret",
		},
		Plugins: map[string]plugin.Plugin{
			"iot": &iot.IoTPluginWrapper{
				Impl: pluginImpl.GetImpl(),
			},
		},
		GRPCServer: plugin.DefaultGRPCServer,
	})
}
