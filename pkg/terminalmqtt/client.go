package terminalmqtt

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
)

type Message struct {
	Topic   string
	Payload []byte
}

type MessageHandler func(context.Context, Message)

type Client interface {
	Connect(ctx context.Context) error
	Disconnect(quiesce time.Duration)
	Publish(ctx context.Context, topic string, payload []byte, qos byte) error
	Subscribe(ctx context.Context, topic string, qos byte, handler MessageHandler) error
}

type PahoClient struct {
	cfg    Config
	client paho.Client
}

func NewPahoClient(cfg Config) (*PahoClient, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	opts := paho.NewClientOptions()
	for _, broker := range cfg.Brokers {
		opts.AddBroker(broker)
	}
	opts.SetClientID(cfg.ClientID)
	opts.SetUsername(cfg.Username)
	opts.SetPassword(cfg.Password)
	opts.SetCleanSession(cfg.CleanSession)
	opts.SetKeepAlive(cfg.KeepAlive)
	opts.SetConnectTimeout(cfg.ConnectTimeout)
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(false)
	opts.SetOnConnectHandler(func(_ paho.Client) {
		log.Printf("mqtt connected client_id=%s brokers=%v", cfg.ClientID, cfg.Brokers)
	})
	opts.SetConnectionLostHandler(func(_ paho.Client, err error) {
		log.Printf("mqtt connection lost: %v", err)
	})
	opts.SetReconnectingHandler(func(_ paho.Client, _ *paho.ClientOptions) {
		log.Printf("mqtt reconnecting client_id=%s", cfg.ClientID)
	})

	return &PahoClient{cfg: cfg, client: paho.NewClient(opts)}, nil
}

func (c *PahoClient) Connect(ctx context.Context) error {
	if c.client == nil {
		return errors.New("mqtt client is nil")
	}
	return waitToken(ctx, c.client.Connect())
}

func (c *PahoClient) Disconnect(quiesce time.Duration) {
	if c.client == nil {
		return
	}
	c.client.Disconnect(uint(quiesce / time.Millisecond))
}

func (c *PahoClient) Publish(ctx context.Context, topic string, payload []byte, qos byte) error {
	if topic == "" {
		return errors.New("topic is required")
	}
	return waitToken(ctx, c.client.Publish(topic, qos, false, payload))
}

func (c *PahoClient) Subscribe(ctx context.Context, topic string, qos byte, handler MessageHandler) error {
	if topic == "" {
		return errors.New("topic is required")
	}
	if handler == nil {
		return errors.New("handler is required")
	}
	token := c.client.Subscribe(topic, qos, func(_ paho.Client, msg paho.Message) {
		payload := append([]byte(nil), msg.Payload()...)
		handler(ctx, Message{Topic: msg.Topic(), Payload: payload})
	})
	return waitToken(ctx, token)
}

func waitToken(ctx context.Context, token paho.Token) error {
	done := make(chan struct{})
	go func() {
		token.Wait()
		close(done)
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		if err := token.Error(); err != nil {
			return fmt.Errorf("mqtt token: %w", err)
		}
		return nil
	}
}
