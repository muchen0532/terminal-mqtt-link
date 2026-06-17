package terminalmqtt

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const DefaultCommandTopicTemplate = "terminal/{deviceId}/cmd"

type Config struct {
	Brokers              []string
	ClientID             string
	Username             string
	Password             string
	TerminalGroupID      string
	TerminalUsername     string
	TerminalPassword     string
	CleanSession         bool
	KeepAlive            time.Duration
	ConnectTimeout       time.Duration
	QoS                  byte
	CommandTopicTemplate string
}

func LoadConfigFromEnv() (Config, error) {
	cfg := Config{
		Brokers:              splitCSV(os.Getenv("MQTT_BROKERS")),
		ClientID:             os.Getenv("MQTT_CLIENT_ID"),
		Username:             os.Getenv("MQTT_USERNAME"),
		Password:             os.Getenv("MQTT_PASSWORD"),
		TerminalGroupID:      os.Getenv("MQTT_TERMINAL_GROUP_ID"),
		TerminalUsername:     os.Getenv("MQTT_TERMINAL_USERNAME"),
		TerminalPassword:     os.Getenv("MQTT_TERMINAL_PASSWORD"),
		CleanSession:         envBool("MQTT_CLEAN_SESSION", false),
		KeepAlive:            envDuration("MQTT_KEEP_ALIVE", 60*time.Second),
		ConnectTimeout:       envDuration("MQTT_CONNECT_TIMEOUT", 10*time.Second),
		QoS:                  byte(envInt("MQTT_QOS", 1)),
		CommandTopicTemplate: envString("MQTT_COMMAND_TOPIC_TEMPLATE", DefaultCommandTopicTemplate),
	}
	if cfg.ClientID == "" {
		cfg.ClientID = aliyunClientIDFromEnv()
	}
	if cfg.TerminalGroupID == "" {
		cfg.TerminalGroupID = groupIDFromClientID(cfg.ClientID)
	}
	if cfg.Username == "" && cfg.Password == "" {
		auth, err := aliyunAuthFromEnv(cfg.ClientID)
		if err != nil {
			return Config{}, err
		}
		cfg.Username = auth.Username
		cfg.Password = auth.Password
	}
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if len(c.Brokers) == 0 {
		return errors.New("MQTT_BROKERS is required")
	}
	if c.ClientID == "" {
		return errors.New("MQTT_CLIENT_ID or MQTT_ALIYUN_GROUP_ID/MQTT_ALIYUN_DEVICE_ID is required")
	}
	if c.QoS > 2 {
		return fmt.Errorf("MQTT_QOS must be 0, 1, or 2")
	}
	if c.CommandTopicTemplate == "" {
		return errors.New("MQTT_COMMAND_TOPIC_TEMPLATE is required")
	}
	return nil
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func envString(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err == nil {
		return d
	}
	seconds, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}
