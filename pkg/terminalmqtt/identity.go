package terminalmqtt

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

type TerminalIdentity struct {
	TenantID    string
	TerminalKey string
	DeviceID    string
}

func (i TerminalIdentity) Validate() error {
	if i.DeviceID == "" {
		if i.TenantID == "" {
			return errors.New("tenant_id is required when device_id is empty")
		}
		if i.TerminalKey == "" {
			return errors.New("terminal_key is required when device_id is empty")
		}
	}
	for name, value := range map[string]string{
		"tenant_id":    i.TenantID,
		"terminal_key": i.TerminalKey,
		"device_id":    i.DeviceID,
	} {
		if value != "" && strings.ContainsAny(value, "/#+") {
			return fmt.Errorf("%s contains invalid mqtt topic segment character", name)
		}
	}
	return nil
}

func ResolveDeviceID(_ context.Context, identity TerminalIdentity) (string, error) {
	if err := identity.Validate(); err != nil {
		return "", err
	}
	if identity.DeviceID != "" {
		return identity.DeviceID, nil
	}
	sum := sha1.Sum([]byte(identity.TenantID + ":" + identity.TerminalKey))
	return "dev_" + hex.EncodeToString(sum[:])[:16], nil
}
