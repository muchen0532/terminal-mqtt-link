package main

import (
	"log"
	"net/http"
	"os"

	"github.com/example/terminal-mqtt-link/internal/api"
	"github.com/example/terminal-mqtt-link/pkg/terminalmqtt"
)

func main() {
	if err := terminalmqtt.LoadEnvFile(".env.local"); err != nil {
		log.Fatalf("load env: %v", err)
	}
	cfg, err := terminalmqtt.LoadConfigFromEnv()
	if err != nil {
		log.Fatalf("load mqtt config: %v", err)
	}

	var credentialProvider terminalmqtt.TerminalCredentialProvider = terminalmqtt.StaticTerminalCredentialProvider{
		Username: cfg.TerminalUsername,
		Password: cfg.TerminalPassword,
	}
	if terminalmqtt.IsConfiguredSecret(os.Getenv("MQTT_TERMINAL_ACCESS_KEY_ID")) &&
		terminalmqtt.IsConfiguredSecret(os.Getenv("MQTT_TERMINAL_ACCESS_KEY_SECRET")) {
		credentialProvider = terminalmqtt.NewAliyunDeviceCredentialProviderFromEnv()
	}

	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("terminal-mqtt-link listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, api.NewRouter(api.Deps{
		MQTTConfig:         cfg,
		CredentialProvider: credentialProvider,
	})))
}
