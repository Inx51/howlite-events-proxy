package configuration

import (
	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Configuration struct {
	OTEL           OtelConfiguration
	TRACING        Tracing
	EVENT_LISTENER EventListener
}

type Tracing struct {
	LEVEL string `env:"HOWLITE_RESOURCE_TRACING_LEVEL" envDefault:"Info"`
}

type OtelConfiguration struct {
	OTEL_SERVICE_NAME                   string `env:"OTEL_SERVICE_NAME"`
	OTEL_EXPORTER_OTLP_PROTOCOL         string `env:"OTEL_EXPORTER_OTLP_PROTOCOL"`
	OTEL_EXPORTER_OTLP_TRACES_PROTOCOL  string `env:"OTEL_EXPORTER_OTLP_TRACES_PROTOCOL"`
	OTEL_EXPORTER_OTLP_METRICS_PROTOCOL string `env:"OTEL_EXPORTER_OTLP_METRICS_PROTOCOL"`
	OTEL_EXPORTER_OTLP_LOGS_PROTOCOL    string `env:"OTEL_EXPORTER_OTLP_LOGS_PROTOCOL"`
}

type EventListener struct {
	EVENT_LISTENER_ENDPOINT string `env:"HOWLITE_RESOURCE_EVENT_LISTENER_ENDPOINT"`
}

//TODO: We should validate the configuration values so we can throw any unexpected configuration errors on startup..

func NewConfiguration() *Configuration {
	return &Configuration{}
}

func ConfigureEnvFiles() {
	godotenv.Overload(".env", ".local.env")
}

func ConfigureEnvironmentVariables(configuration *Configuration) {
	env.Parse(configuration)
}
