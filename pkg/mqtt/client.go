package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/hashicorp/go-hclog"
)

type Config struct {
	Broker   string
	Port     int
	ClientID string
	Username string
	Password string
	Topic    string
}

type DataHandler func(ctx context.Context, productKey, deviceKey string, payload map[string]interface{}) error

type Client struct {
	client   mqtt.Client
	logger   hclog.Logger
	config   Config
	handler  DataHandler
	ctx      context.Context
}

func NewClient(config Config, logger hclog.Logger) *Client {
	return &Client{
		config: config,
		logger: logger,
	}
}

func (c *Client) Connect(ctx context.Context, handler DataHandler) error {
	c.ctx = ctx
	c.handler = handler

	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s:%d", c.config.Broker, c.config.Port))
	opts.SetClientID(c.config.ClientID)
	
	if c.config.Username != "" {
		opts.SetUsername(c.config.Username)
	}
	if c.config.Password != "" {
		opts.SetPassword(c.config.Password)
	}

	opts.SetAutoReconnect(true)
	opts.SetCleanSession(true)
	opts.SetOnConnectHandler(c.onConnect)
	opts.SetConnectionLostHandler(c.onConnectionLost)

	c.client = mqtt.NewClient(opts)

	token := c.client.Connect()
	if token.Error() != nil {
		return fmt.Errorf("failed to connect to MQTT broker: %w", token.Error())
	}

	c.logger.Info("Connected to MQTT broker", "broker", c.config.Broker, "port", c.config.Port)
	return nil
}

func (c *Client) onConnect(client mqtt.Client) {
	c.logger.Info("MQTT client connected")
	
	topic := c.config.Topic
	if topic == "" {
		topic = "/iot/#"
	}

	token := client.Subscribe(topic, 1, c.messageHandler)
	if token.Error() != nil {
		c.logger.Error("Failed to subscribe to topic", "topic", topic, "error", token.Error())
		return
	}

	c.logger.Info("Subscribed to topic", "topic", topic)
}

func (c *Client) onConnectionLost(client mqtt.Client, err error) {
	c.logger.Error("MQTT connection lost", "error", err)
}

func (c *Client) messageHandler(client mqtt.Client, msg mqtt.Message) {
	topic := msg.Topic()
	payload := msg.Payload()

	c.logger.Debug("Received message", "topic", topic, "payload", string(payload))

	productKey, deviceKey, err := c.parseTopic(topic)
	if err != nil {
		c.logger.Warn("Failed to parse topic", "topic", topic, "error", err)
		return
	}

	var data map[string]interface{}
	if err := json.Unmarshal(payload, &data); err != nil {
		c.logger.Warn("Failed to unmarshal payload", "topic", topic, "error", err, "payload", string(payload))
		return
	}

	if c.handler != nil {
		if err := c.handler(c.ctx, productKey, deviceKey, data); err != nil {
			c.logger.Error("Failed to handle message", "topic", topic, "error", err)
		}
	}
}

func (c *Client) parseTopic(topic string) (productKey, deviceKey string, err error) {
	parts := strings.Split(topic, "/")
	
	if len(parts) < 4 {
		return "", "", fmt.Errorf("invalid topic format: %s", topic)
	}

	if parts[1] != "iot" {
		return "", "", fmt.Errorf("invalid topic prefix: %s", topic)
	}

	productKey = parts[2]
	deviceKey = parts[3]

	if productKey == "" || deviceKey == "" {
		return "", "", fmt.Errorf("empty productKey or deviceKey in topic: %s", topic)
	}

	return productKey, deviceKey, nil
}

func (c *Client) Disconnect() {
	if c.client != nil && c.client.IsConnected() {
		c.client.Disconnect(250)
		c.logger.Info("Disconnected from MQTT broker")
	}
}

func (c *Client) IsConnected() bool {
	return c.client != nil && c.client.IsConnected()
}

func (c *Client) Publish(topic string, qos byte, retained bool, payload interface{}) error {
	if !c.IsConnected() {
		return fmt.Errorf("MQTT client is not connected")
	}

	token := c.client.Publish(topic, qos, retained, payload)
	if token.Error() != nil {
		return fmt.Errorf("failed to publish message: %w", token.Error())
	}

	c.logger.Debug("Published message", "topic", topic)
	return nil
}
