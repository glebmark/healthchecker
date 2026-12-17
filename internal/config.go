package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"sigs.k8s.io/yaml"
)

type Config struct {
	Defaults  Defaults   `json:"defaults"`
	Report    Report     `json:"report"`
	Customers []Customer `json:"customers"`
}

type Defaults struct {
	Interval         Duration `json:"interval"`
	Timeout          Duration `json:"timeout"`
	FailThreshold    int      `json:"fail_threshold"`
	RecoverThreshold int      `json:"recover_threshold"`
	ExpectStatus     int      `json:"expect_status"`
}

type Report struct {
	At       string `json:"at"`
	Timezone string `json:"timezone"`
}

type Customer struct {
	Name          string         `json:"name"`
	Installations []Installation `json:"installations"`
}

type Installation struct {
	Name string `json:"name"`
	Apps []App  `json:"apps"`
}

type App struct {
	Name     string    `json:"name"`
	URL      string    `json:"url"`
	Interval *Duration `json:"interval,omitempty"`
	Timeout  *Duration `json:"timeout,omitempty"`
}

type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("duration must be a string like \"30s\", got %s", b)
	}
	parsed, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	d.Duration = parsed
	return nil
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := yaml.UnmarshalStrict(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if err := cfg.Report.validate(); err != nil {
		return nil, fmt.Errorf("invalid config %s: report: %w", path, err)
	}
	return &cfg, nil
}

func (s Report) validate() error {
	if _, err := time.Parse("15:04", s.At); err != nil {
		return fmt.Errorf("at: %w", err)
	}
	if s.Timezone == "" {
		return errors.New("timezone: must be set")
	}
	if _, err := time.LoadLocation(s.Timezone); err != nil {
		return fmt.Errorf("timezone: %w", err)
	}
	return nil
}
