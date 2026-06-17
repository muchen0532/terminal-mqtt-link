package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/example/terminal-mqtt-link/pkg/terminalmqtt"
)

type mqttTestCommandRequest struct {
	TenantID    string         `json:"tenant_id"`
	TerminalKey string         `json:"terminal_key"`
	DeviceID    string         `json:"device_id"`
	Action      string         `json:"action"`
	Payload     map[string]any `json:"payload"`
}

type mqttTestCommandResponse struct {
	Topic     string                      `json:"topic"`
	CommandID string                      `json:"command_id"`
	Command   terminalmqtt.CommandPayload `json:"command"`
}

func (h handlers) publishMQTTTestCommand(w http.ResponseWriter, r *http.Request) {
	var req mqttTestCommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	identity := terminalmqtt.TerminalIdentity{
		TenantID:    req.TenantID,
		TerminalKey: req.TerminalKey,
		DeviceID:    req.DeviceID,
	}
	if err := identity.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	client, err := terminalmqtt.NewPahoClient(h.mqttConfig)
	if err != nil {
		log.Printf("mqtt test command new client: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if err := client.Connect(ctx); err != nil {
		log.Printf("mqtt test command connect: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer client.Disconnect(250 * time.Millisecond)

	now := time.Now()
	action := req.Action
	if action == "" {
		action = "test_message"
	}
	payload := req.Payload
	if payload == nil {
		payload = map[string]any{
			"message": "hello terminal",
			"source":  "terminal-mqtt-link",
		}
	}
	command := terminalmqtt.CommandPayload{
		CommandID: "cmd_test_" + now.Format("20060102150405"),
		Action:    action,
		Payload:   payload,
		CreatedAt: now,
		ExpiresAt: now.Add(5 * time.Minute),
	}
	topic, err := terminalmqtt.PublishCommand(ctx, client, h.mqttConfig, identity, command)
	if err != nil {
		log.Printf("mqtt test command publish: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	deviceID, err := terminalmqtt.ResolveDeviceID(ctx, identity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	command.DeviceID = deviceID
	command.TenantID = identity.TenantID
	command.TerminalKey = identity.TerminalKey
	writeJSON(w, mqttTestCommandResponse{
		Topic:     topic,
		CommandID: command.CommandID,
		Command:   command,
	})
}
