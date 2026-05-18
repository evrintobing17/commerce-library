package config

import (
	"time"

	"github.com/evrintobing17/commerce-lab/commerce-lib/helper"
)

// App Base Config
type BaseConfig struct {
	AppName  string
	Env      string
	LogLevel string
	Port     int
}

type KafkaConfig struct {
	Brokers  []string
	DLQTopic string
}

type DBConfig struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type GRPCConfig struct {
	Address string
	Timeout time.Duration
}

// function to load App config
func LoadBase() BaseConfig {
	return BaseConfig{
		AppName:  helper.MustGet("APP_NAME"),
		Env:      helper.GetOrDefault("ENV", "development"),
		LogLevel: helper.GetOrDefault("LOG_LEVEL", "INFO"),
		Port:     helper.MustGetInt("PORT"),
	}
}

// function to load kafka config
func LoadKafka() KafkaConfig {
	return KafkaConfig{
		Brokers:  []string{helper.MustGet("KAFKA_BROKERS")},
		DLQTopic: helper.GetOrDefault("KAFKA_DLQ_TOPIC", "dlq.general"),
	}
}

// function to load db config
func LoadDB() DBConfig {
	return DBConfig{
		DSN:             helper.MustGet("DB_DSN"),
		MaxOpenConns:    helper.GetOrDefaultInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    helper.GetOrDefaultInt("DB_MAX_IDLE_CONNS", 5),
		ConnMaxLifetime: helper.GetOrDefaultDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
	}
}

// function to load grpc config
func LoadGRPC(serviceEnvPrefix string) GRPCConfig {
	return GRPCConfig{
		Address: helper.MustGet(serviceEnvPrefix + "_GRPC_ADDRESS"),
		Timeout: helper.GetOrDefaultDuration(serviceEnvPrefix+"_GRPC_TIMEOUT", 3*time.Second),
	}
}
