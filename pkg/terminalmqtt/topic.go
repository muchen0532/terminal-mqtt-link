package terminalmqtt

import (
	"errors"
	"strings"
)

type CommandTopicData struct {
	DeviceID    string
	TenantID    string
	TerminalKey string
}

func CommandTopic(template string, data CommandTopicData) (string, error) {
	if template == "" {
		return "", errors.New("topic template is required")
	}
	if strings.Contains(template, "{deviceId}") {
		if err := validateTopicSegment("device_id", data.DeviceID); err != nil {
			return "", err
		}
	}
	if strings.Contains(template, "{tenantId}") {
		if err := validateTopicSegment("tenant_id", data.TenantID); err != nil {
			return "", err
		}
	}
	if strings.Contains(template, "{terminalKey}") {
		if err := validateTopicSegment("terminal_key", data.TerminalKey); err != nil {
			return "", err
		}
	}
	topic := strings.ReplaceAll(template, "{deviceId}", data.DeviceID)
	topic = strings.ReplaceAll(topic, "{tenantId}", data.TenantID)
	topic = strings.ReplaceAll(topic, "{terminalKey}", data.TerminalKey)
	return topic, nil
}

func AckTopic(deviceID string) (string, error) {
	if err := validateTopicSegment("device_id", deviceID); err != nil {
		return "", err
	}
	return "terminal/" + deviceID + "/ack", nil
}

func StatusTopic(deviceID string) (string, error) {
	if err := validateTopicSegment("device_id", deviceID); err != nil {
		return "", err
	}
	return "terminal/" + deviceID + "/status", nil
}

func validateTopicSegment(name, value string) error {
	if value == "" {
		return errors.New(name + " is required")
	}
	if strings.ContainsAny(value, "/#+") {
		return errors.New(name + " contains invalid mqtt topic segment character")
	}
	return nil
}
