package terminalmqtt

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
)

type aliyunAuth struct {
	Username string
	Password string
}

func aliyunClientIDFromEnv() string {
	groupID := os.Getenv("MQTT_ALIYUN_GROUP_ID")
	deviceID := os.Getenv("MQTT_ALIYUN_DEVICE_ID")
	if groupID == "" || deviceID == "" {
		return ""
	}
	return groupID + "@@@" + deviceID
}

func aliyunAuthFromEnv(clientID string) (aliyunAuth, error) {
	accessKeyID := os.Getenv("MQTT_ALIYUN_ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("MQTT_ALIYUN_ACCESS_KEY_SECRET")
	instanceID := os.Getenv("MQTT_ALIYUN_INSTANCE_ID")
	if accessKeyID == "" && accessKeySecret == "" && instanceID == "" {
		return aliyunAuth{}, nil
	}
	if clientID == "" || accessKeyID == "" || accessKeySecret == "" || instanceID == "" {
		return aliyunAuth{}, errors.New("MQTT_ALIYUN_ACCESS_KEY_ID, MQTT_ALIYUN_ACCESS_KEY_SECRET, MQTT_ALIYUN_INSTANCE_ID, and client id are required for Aliyun auth")
	}
	return aliyunAuth{
		Username: fmt.Sprintf("Signature|%s|%s", accessKeyID, instanceID),
		Password: hmacSHA1Base64(clientID, accessKeySecret),
	}, nil
}

func hmacSHA1Base64(message, secret string) string {
	mac := hmac.New(sha1.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
