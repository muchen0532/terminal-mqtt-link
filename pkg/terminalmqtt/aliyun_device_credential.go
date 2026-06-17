package terminalmqtt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	openapi "github.com/alibabacloud-go/darabonba-openapi/client"
	onsmqtt "github.com/alibabacloud-go/onsmqtt-20200420/client"
	"github.com/alibabacloud-go/tea/tea"
)

type AliyunDeviceCredentialProvider struct {
	AccessKeyID     string
	AccessKeySecret string
	InstanceID      string
	Endpoint        string
	RegionID        string
}

func NewAliyunDeviceCredentialProviderFromEnv() AliyunDeviceCredentialProvider {
	return AliyunDeviceCredentialProvider{
		AccessKeyID:     os.Getenv("MQTT_TERMINAL_ACCESS_KEY_ID"),
		AccessKeySecret: os.Getenv("MQTT_TERMINAL_ACCESS_KEY_SECRET"),
		InstanceID:      firstConfigured(os.Getenv("MQTT_TERMINAL_INSTANCE_ID"), os.Getenv("MQTT_ALIYUN_INSTANCE_ID")),
		Endpoint:        os.Getenv("MQTT_TERMINAL_ENDPOINT"),
		RegionID:        os.Getenv("MQTT_TERMINAL_REGION_ID"),
	}
}

func (p AliyunDeviceCredentialProvider) ResolveTerminalCredential(ctx context.Context, deviceID, clientID string, identity TerminalIdentity) (DeviceCredential, error) {
	_ = ctx
	_ = deviceID
	_ = identity

	if err := p.validate(clientID); err != nil {
		return DeviceCredential{}, err
	}
	apiClient, err := p.newClient()
	if err != nil {
		return DeviceCredential{}, err
	}

	credential, err := p.registerDeviceCredential(apiClient, clientID)
	if err != nil {
		credential, err = p.getDeviceCredential(apiClient, clientID)
	}
	if err != nil {
		return DeviceCredential{}, err
	}
	return p.buildDeviceCredential(clientID, credential)
}

func (p AliyunDeviceCredentialProvider) validate(clientID string) error {
	if clientID == "" || p.AccessKeyID == "" || p.AccessKeySecret == "" || p.InstanceID == "" {
		return errors.New("MQTT_TERMINAL_ACCESS_KEY_ID, MQTT_TERMINAL_ACCESS_KEY_SECRET, MQTT_TERMINAL_INSTANCE_ID, and client id are required for Aliyun device credential")
	}
	return nil
}

func (p AliyunDeviceCredentialProvider) newClient() (*onsmqtt.Client, error) {
	regionID := p.RegionID
	if regionID == "" {
		regionID = "cn-shenzhen"
	}
	endpoint := p.Endpoint
	if endpoint == "" {
		endpoint = "onsmqtt.cn-shenzhen.aliyuncs.com"
	}
	return onsmqtt.NewClient(&openapi.Config{
		AccessKeyId:     tea.String(p.AccessKeyID),
		AccessKeySecret: tea.String(p.AccessKeySecret),
		Endpoint:        tea.String(endpoint),
		RegionId:        tea.String(regionID),
	})
}

func (p AliyunDeviceCredentialProvider) registerDeviceCredential(apiClient *onsmqtt.Client, clientID string) (rawDeviceCredential, error) {
	resp, err := apiClient.RegisterDeviceCredential((&onsmqtt.RegisterDeviceCredentialRequest{}).
		SetInstanceId(p.InstanceID).
		SetClientId(clientID))
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Body == nil || resp.Body.DeviceCredential == nil {
		return nil, errors.New("aliyun RegisterDeviceCredential returned empty device credential")
	}
	return registerDeviceCredential{resp.Body.DeviceCredential}, nil
}

func (p AliyunDeviceCredentialProvider) getDeviceCredential(apiClient *onsmqtt.Client, clientID string) (rawDeviceCredential, error) {
	resp, err := apiClient.GetDeviceCredential((&onsmqtt.GetDeviceCredentialRequest{}).
		SetInstanceId(p.InstanceID).
		SetClientId(clientID))
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Body == nil || resp.Body.DeviceCredential == nil {
		return nil, errors.New("aliyun GetDeviceCredential returned empty device credential")
	}
	return getDeviceCredential{resp.Body.DeviceCredential}, nil
}

type rawDeviceCredential interface {
	accessKeyID() string
	accessKeySecret() string
}

type registerDeviceCredential struct {
	credential *onsmqtt.RegisterDeviceCredentialResponseBodyDeviceCredential
}

func (c registerDeviceCredential) accessKeyID() string {
	return tea.StringValue(c.credential.DeviceAccessKeyId)
}

func (c registerDeviceCredential) accessKeySecret() string {
	return tea.StringValue(c.credential.DeviceAccessKeySecret)
}

type getDeviceCredential struct {
	credential *onsmqtt.GetDeviceCredentialResponseBodyDeviceCredential
}

func (c getDeviceCredential) accessKeyID() string {
	return tea.StringValue(c.credential.DeviceAccessKeyId)
}

func (c getDeviceCredential) accessKeySecret() string {
	return tea.StringValue(c.credential.DeviceAccessKeySecret)
}

func (p AliyunDeviceCredentialProvider) buildDeviceCredential(clientID string, raw rawDeviceCredential) (DeviceCredential, error) {
	accessKeyID := raw.accessKeyID()
	accessKeySecret := raw.accessKeySecret()
	if accessKeyID == "" || accessKeySecret == "" {
		return DeviceCredential{}, errors.New("aliyun device credential missing access key id or secret")
	}
	return DeviceCredential{
		Username: fmt.Sprintf("DeviceCredential|%s|%s", accessKeyID, p.InstanceID),
		Password: hmacSHA1Base64(clientID, accessKeySecret),
	}, nil
}

func IsConfiguredSecret(value string) bool {
	value = strings.TrimSpace(value)
	return value != "" && !strings.HasPrefix(value, "YOUR_")
}

func firstConfigured(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
