package api

import (
	"net/http"

	"github.com/example/terminal-mqtt-link/pkg/terminalmqtt"
)

type Deps struct {
	MQTTConfig         terminalmqtt.Config
	CredentialProvider terminalmqtt.TerminalCredentialProvider
}

func NewRouter(deps Deps) http.Handler {
	h := handlers{
		mqttConfig:         deps.MQTTConfig,
		credentialProvider: deps.CredentialProvider,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /v1/mqtt/terminal/register", h.registerMQTTTerminal)
	mux.HandleFunc("POST /v1/mqtt/terminal/test-command", h.publishMQTTTestCommand)
	return mux
}

type handlers struct {
	mqttConfig         terminalmqtt.Config
	credentialProvider terminalmqtt.TerminalCredentialProvider
}
