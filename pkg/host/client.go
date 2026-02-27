package host

import (
	"fmt"
	"os/exec"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	"github.com/shutwt/hoshikuzu-plugin-iot/pkg/iot"
)

type IoTManager struct {
	pluginPath string
	logger     hclog.Logger
	client     *plugin.Client
	impl       iot.IoTPlugin
}

func NewIoTManager(pluginPath string, logger hclog.Logger) *IoTManager {
	return &IoTManager{
		pluginPath: pluginPath,
		logger:     logger,
	}
}

func (m *IoTManager) Start() error {
	handshakeConfig := plugin.HandshakeConfig{
		ProtocolVersion:  1,
		MagicCookieKey:   "IOT_PLUGIN",
		MagicCookieValue: "iot-plugin-secret",
	}

	pluginMap := map[string]plugin.Plugin{
		"iot": &iot.IoTPluginWrapper{},
	}

	m.client = plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig:  handshakeConfig,
		Plugins:          pluginMap,
		Cmd:              exec.Command(m.pluginPath),
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolGRPC},
		Logger:           m.logger,
	})

	rpcClient, err := m.client.Client()
	if err != nil {
		return fmt.Errorf("failed to get RPC client: %w", err)
	}

	raw, err := rpcClient.Dispense("iot")
	if err != nil {
		return fmt.Errorf("failed to dispense plugin: %w", err)
	}

	m.impl = raw.(iot.IoTPlugin)
	return nil
}

func (m *IoTManager) Stop() {
	if m.client != nil {
		m.client.Kill()
	}
}

func (m *IoTManager) GetPlugin() iot.IoTPlugin {
	return m.impl
}
