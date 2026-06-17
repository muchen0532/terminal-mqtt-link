package api

import (
	"encoding/json"
	"net"
	"net/http"

	"github.com/example/terminal-mqtt-link/pkg/terminalmqtt"
)

type mqttRegisterRequest struct {
	TenantID    string `json:"tenant_id"`
	TerminalKey string `json:"terminal_key"`
	DeviceID    string `json:"device_id"`
	Model       string `json:"model"`
	SN          string `json:"sn"`
	ClientIP    string `json:"client_ip"`
}

type mqttRegisterResponse struct {
	DeviceID string                      `json:"device_id"`
	MQTT     terminalmqtt.TerminalConfig `json:"mqtt"`
}

func (h handlers) registerMQTTTerminal(w http.ResponseWriter, r *http.Request) {
	var req mqttRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	if req.ClientIP == "" {
		req.ClientIP = clientIP(r)
	}
	_ = req.Model
	_ = req.SN
	_ = req.ClientIP

	identity := terminalmqtt.TerminalIdentity{
		TenantID:    req.TenantID,
		TerminalKey: req.TerminalKey,
		DeviceID:    req.DeviceID,
	}
	cfg, err := terminalmqtt.BuildTerminalConfig(r.Context(), h.mqttConfig, identity, h.credentialProvider)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	deviceID, err := terminalmqtt.ResolveDeviceID(r.Context(), identity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, mqttRegisterResponse{DeviceID: deviceID, MQTT: cfg})
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func writeJSON(w http.ResponseWriter, out any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}
