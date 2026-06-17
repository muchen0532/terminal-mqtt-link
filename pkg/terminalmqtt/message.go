package terminalmqtt

import (
	"context"
	"encoding/json"
	"time"
)

type CommandPayload struct {
	CommandID   string         `json:"command_id"`
	DeviceID    string         `json:"device_id,omitempty"`
	TenantID    string         `json:"tenant_id,omitempty"`
	TerminalKey string         `json:"terminal_key,omitempty"`
	Action      string         `json:"action"`
	Payload     map[string]any `json:"payload,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	ExpiresAt   time.Time      `json:"expires_at"`
}

func PublishCommand(ctx context.Context, client Client, cfg Config, identity TerminalIdentity, command CommandPayload) (string, error) {
	deviceID, err := ResolveDeviceID(ctx, identity)
	if err != nil {
		return "", err
	}
	topic, err := CommandTopic(cfg.CommandTopicTemplate, CommandTopicData{
		DeviceID:    deviceID,
		TenantID:    identity.TenantID,
		TerminalKey: identity.TerminalKey,
	})
	if err != nil {
		return "", err
	}
	command.DeviceID = deviceID
	command.TenantID = identity.TenantID
	command.TerminalKey = identity.TerminalKey
	if command.CreatedAt.IsZero() {
		command.CreatedAt = time.Now()
	}
	payload, err := json.Marshal(command)
	if err != nil {
		return "", err
	}
	return topic, client.Publish(ctx, topic, payload, cfg.QoS)
}
