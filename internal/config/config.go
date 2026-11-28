package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ProducerConfig struct {
	PodID           string
	Brokers         []string
	UserStart       int
	UserEnd         int
	EventsPerSecond int
	KeyMode         string
}

func LoadProducer() (ProducerConfig, error) {
	config := ProducerConfig{
		PodID:           os.Getenv("PRODUCER_POD"),
		Brokers:         strings.Split(os.Getenv("KAFKA_BROKERS"), ","),
		KeyMode:         os.Getenv("KEY_MODE"),
		EventsPerSecond: 10,
	}
	if config.KeyMode == "" {
		config.KeyMode = "user_id"
	}

	var err error
	if config.UserStart, err = envInt("USER_START"); err != nil {
		return ProducerConfig{}, err
	}
	if config.UserEnd, err = envInt("USER_END"); err != nil {
		return ProducerConfig{}, err
	}
	if value := os.Getenv("EVENTS_PER_SECOND"); value != "" {
		if config.EventsPerSecond, err = strconv.Atoi(value); err != nil {
			return ProducerConfig{}, fmt.Errorf("parse EVENTS_PER_SECOND: %w", err)
		}
	}
	if config.PodID == "" || len(config.Brokers) == 0 || config.Brokers[0] == "" ||
		config.UserStart > config.UserEnd || config.EventsPerSecond <= 0 ||
		(config.KeyMode != "user_id" && config.KeyMode != "none") {
		return ProducerConfig{}, fmt.Errorf("invalid producer configuration")
	}
	return config, nil
}

func envInt(name string) (int, error) {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}
	return value, nil
}
