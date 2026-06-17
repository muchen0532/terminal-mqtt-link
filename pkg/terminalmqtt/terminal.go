package terminalmqtt

import (
	"context"
	"errors"
	"strings"
)

type TerminalConfig struct {
	Brokers      []string `json:"brokers"`
	ClientID     string   `json:"client_id"`
	Username     string   `json:"username"`
	Password     string   `json:"password"`
	CommandTopic string   `json:"command_topic"`
	AckTopic     string   `json:"ack_topic"`
	StatusTopic  string   `json:"status_topic"`
	QoS          byte     `json:"qos"`
	CleanSession bool     `json:"clean_session"`
	KeepAliveSec int      `json:"keep_alive_sec"`
}

func BuildTerminalConfig(ctx context.Context, cfg Config, identity TerminalIdentity, credentialProvider TerminalCredentialProvider) (TerminalConfig, error) {
	deviceID, err := ResolveDeviceID(ctx, identity)
	if err != nil {
		return TerminalConfig{}, err
	}
	clientID, err := TerminalClientID(cfg.TerminalGroupID, deviceID)
	if err != nil {
		return TerminalConfig{}, err
	}
	commandTopic, err := CommandTopic(cfg.CommandTopicTemplate, CommandTopicData{
		DeviceID:    deviceID,
		TenantID:    identity.TenantID,
		TerminalKey: identity.TerminalKey,
	})
	if err != nil {
		return TerminalConfig{}, err
	}
	ackTopic, err := AckTopic(deviceID)
	if err != nil {
		return TerminalConfig{}, err
	}
	statusTopic, err := StatusTopic(deviceID)
	if err != nil {
		return TerminalConfig{}, err
	}
	if credentialProvider == nil {
		credentialProvider = StaticTerminalCredentialProvider{
			Username: cfg.TerminalUsername,
			Password: cfg.TerminalPassword,
		}
	}
	credential, err := credentialProvider.ResolveTerminalCredential(ctx, deviceID, clientID, identity)
	if err != nil {
		return TerminalConfig{}, err
	}
	return TerminalConfig{
		Brokers:      cfg.Brokers,
		ClientID:     clientID,
		Username:     credential.Username,
		Password:     credential.Password,
		CommandTopic: commandTopic,
		AckTopic:     ackTopic,
		StatusTopic:  statusTopic,
		QoS:          cfg.QoS,
		CleanSession: cfg.CleanSession,
		KeepAliveSec: int(cfg.KeepAlive.Seconds()),
	}, nil
}

func TerminalClientID(groupID, deviceID string) (string, error) {
	if groupID == "" {
		return "", errors.New("terminal group id is required")
	}
	if deviceID == "" {
		return "", errors.New("device id is required")
	}
	return groupID + "@@@term_" + deviceID, nil
}

func groupIDFromClientID(clientID string) string {
	groupID, _, ok := strings.Cut(clientID, "@@@")
	if !ok {
		return ""
	}
	return groupID
}
