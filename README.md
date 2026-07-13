
<p>
	<img src="https://img.shields.io/badge/status-work%20in%20progress-orange" alt="status"/>
</p>

> [!IMPORTANT]  
> This project is a work in progress. Nothing here is stable — expect breaking changes to the code, configuration, and this documentation until a first release is tagged.

# Howlite Events Proxy

> A broker-agnostic bridge for relaying messages between messaging systems.

Howlite Events Proxy consumes messages from a queue, topic, or subscription on one message broker and forwards ("proxies") each message to a destination on another broker — or another instance of the same broker. The goal is to let you connect systems that speak different messaging protocols (or different environments of the same protocol) without writing one-off bridging code for every combination.

Planned support for both source and destination sides includes:

- **RabbitMQ**
- **Amazon SQS**
- **Azure Service Bus**
- **ZeroMQ**
- **ActiveMQ Artemis**

Any supported broker can act as a source, a destination, or both — including relaying between two instances of the same broker technology (e.g. RabbitMQ to RabbitMQ across environments).

---

## ✨ Features

- **Broker-agnostic proxying:** Consume from one broker's queue/topic/subscription and publish to another
- **Mix and match:** Source and destination brokers can be the same technology or different
- **OpenTelemetry:** Metrics & tracing built-in
- **Easy config:** Environment variables or .env

> [!NOTE]
> Broker connectors are still being built out. Check the source under [src/events](src/events) for the current state of implementation.

---

## 🚀 Quick Start

```
!! DOCKER IMAGE WILL BE AVAILABLE LATER FOR USE !!
!! BELOW INSTRUCTIONS MIGHT CHANGE !!
```

```sh
git clone https://github.com/inx51/howlite-events-proxy.git
cd src
go build -o howlite-events-proxy ./src
./howlite-events-proxy
```

---

## ⚙️ Configuration

Set via environment variables. This list reflects what's implemented today and will grow as broker connectors are added.

### Event Listener

| Variable | Default | Description |
|---|---|---|
| HOWLITE_RESOURCE_EVENT_LISTENER_ENDPOINT |  | Endpoint of the source broker to consume events from |

### Telemetry

| Variable | Default | Description |
|---|---|---|
| HOWLITE_RESOURCE_TRACING_LEVEL | Info | Tracing level |

Support for standard OTEL environment variables.
Read more [here](https://opentelemetry.io/docs/specs/otel/configuration/sdk-environment-variables/)

---

## 📄 License

[MIT](LICENSE)
