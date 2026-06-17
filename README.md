# terminal-mqtt-link

`terminal-mqtt-link` is a minimal terminal-to-MQTT link service. It focuses on the reusable part of a terminal platform: registering a terminal, generating its MQTT connection profile, and publishing a command to that terminal.

`terminal-mqtt-link` 是一个最小化的 terminal MQTT 接入服务，聚焦在终端平台里最容易复用的部分：terminal 注册、MQTT connection profile 生成，以及向 terminal publish command。

## Features

- Register a terminal and return a stable `device_id`.
- Generate the MQTT connection profile used by the terminal.
- Generate command, ACK, and status topics.
- Publish a test command through the configured MQTT broker.
- Support static MQTT username/password for local brokers such as Mosquitto or EMQX.
- Support Aliyun MQTT DeviceCredential for one-device-one-secret deployments.
- Run stateless by default.
- Keep out admin UI, Android app, config sync, OTA, and business-domain code.

- 注册 terminal 并返回稳定的 `device_id`。
- 生成 terminal 连接 MQTT broker 所需的 connection profile。
- 生成 command、ACK、status topic。
- 通过配置的 MQTT broker publish test command。
- 支持 Mosquitto、EMQX 等本地 broker 常用的静态 MQTT username/password。
- 支持 Aliyun MQTT DeviceCredential，用于一机一密场景。
- 默认以 stateless 方式运行。
- 不包含 admin UI、Android app、config sync、OTA 和具体业务域代码。

## Directory Layout

```text
terminal-mqtt-link/
|-- cmd/
|   `-- server/          # HTTP server entry point
|-- internal/
|   `-- api/             # Register and test-command HTTP handlers
|-- pkg/
|   `-- terminalmqtt/    # MQTT config, topic, credential, and publish helpers
|-- docs/
|   `-- images/          # README screenshots
|-- .env.sample
|-- go.mod
`-- README.md
```

`pkg/terminalmqtt` contains the reusable terminal MQTT logic. `internal/api` keeps the HTTP API thin and intentionally limited to register and test-command.

`pkg/terminalmqtt` 保存可复用的 terminal MQTT 逻辑；`internal/api` 只保留 register 和 test-command 相关的 HTTP API。

## API

```text
GET  /healthz
POST /v1/mqtt/terminal/register
POST /v1/mqtt/terminal/test-command
```

## Local Setup

For Windows local testing, Mosquitto is enough. Start Mosquitto as a Windows service or run it manually, then configure this service to connect to `127.0.0.1:1883`.

Windows 本地测试使用 Mosquitto 即可。可以让 Mosquitto 作为 Windows service 运行，也可以手动启动，然后让本服务连接 `127.0.0.1:1883`。

```powershell
Copy-Item .env.sample .env.local
go run ./cmd/server
```

Minimal `.env.local`:

最小 `.env.local` 示例：

```env
SERVER_ADDR=:8080
MQTT_BROKERS=tcp://127.0.0.1:1883
MQTT_CLIENT_ID=terminal-mqtt-link-server
MQTT_TERMINAL_GROUP_ID=GID_terminal
MQTT_CLEAN_SESSION=false
MQTT_KEEP_ALIVE=60s
MQTT_CONNECT_TIMEOUT=10s
MQTT_QOS=1
MQTT_COMMAND_TOPIC_TEMPLATE=terminal/{deviceId}/cmd
```

## Register A Terminal

Register a terminal to receive the MQTT profile it should use.

调用 register 接口，为 terminal 获取后续连接 MQTT broker 所需的 profile。

```bash
curl --location 'http://127.0.0.1:8080/v1/mqtt/terminal/register' \
--header 'Content-Type: application/json' \
--data '{
  "tenant_id": "demo",
  "terminal_key": "room-101",
  "model": "android-tv",
  "sn": "sn-001"
}'
```

Example response:

返回示例：

```json
{
  "device_id": "dev_cc164a807f5f5cd1",
  "mqtt": {
    "brokers": [
        "tcp://127.0.0.1:1883"
    ],
    "client_id": "GID_terminal@@@term_dev_cc164a807f5f5cd1",
    "username": "",
    "password": "",
    "command_topic": "terminal/dev_cc164a807f5f5cd1/cmd",
    "ack_topic": "terminal/dev_cc164a807f5f5cd1/ack",
    "status_topic": "terminal/dev_cc164a807f5f5cd1/status",
    "qos": 1,
    "clean_session": false,
    "keep_alive_sec": 60
  }
}
```

![Register API Response](docs/images/register-response.png)

The terminal should connect with this profile and subscribe to `command_topic`.

terminal 应使用这份 profile 建立 MQTT connection，并订阅 `command_topic`。

## Publish A Test Command

Publish a test command to the selected terminal:

向指定 terminal publish 一条 test command：

```bash
curl --location 'http://127.0.0.1:8080/v1/mqtt/terminal/test-command' \
--header 'Content-Type: application/json' \
--data '{
  "tenant_id": "demo",
  "terminal_key": "room-101",
  "action": "test_message",
  "payload": {
    "message": "hello terminal",
    "source": "postman"
  }
}'
```

![Test Command API Response](docs/images/test-command.png)

To verify the full path, subscribe to the returned `command_topic` in MQTTX before sending the command. For quick debugging, `terminal/+/cmd` can be used as a wildcard subscription.

要验证完整链路，可以先在 MQTTX 中订阅 register 返回的 `command_topic`，再调用 test-command 接口。调试时也可以用 `terminal/+/cmd` 作为 wildcard subscription。

![MQTTX Received Command](docs/images/mqttx-command.png)
