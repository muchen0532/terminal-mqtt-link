package terminalmqtt

import "context"

type DeviceCredential struct {
	Username string
	Password string
}

type TerminalCredentialProvider interface {
	ResolveTerminalCredential(ctx context.Context, deviceID, clientID string, identity TerminalIdentity) (DeviceCredential, error)
}

type StaticTerminalCredentialProvider struct {
	Username string
	Password string
}

func (p StaticTerminalCredentialProvider) ResolveTerminalCredential(context.Context, string, string, TerminalIdentity) (DeviceCredential, error) {
	return DeviceCredential{Username: p.Username, Password: p.Password}, nil
}
