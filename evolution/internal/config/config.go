package config

import (
	"fmt"
	"os"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/ilyakaznacheev/cleanenv"
)

const defaultConfigPath = "config.yaml"

type Config struct {
	Postgres PostgresConfig `yaml:"postgres"`
	NATS     NATSConfig     `yaml:"nats"`
	Skills   SkillsConfig   `yaml:"skills"`
	AI       AIConfig       `yaml:"ai"`
}

type PostgresConfig struct {
	DSN string `yaml:"dsn" env:"POSTGRES_DSN"`
}

type NATSConfig struct {
	URL string `yaml:"url" env:"NATS_URL" env-default:"nats://127.0.0.1:4222"`
}

type SkillsConfig struct {
	Addr    string        `yaml:"addr"    env:"SKILLS_GRPC_ADDR"    env-default:"127.0.0.1:50051"`
	Timeout time.Duration `yaml:"timeout" env:"SKILLS_GRPC_TIMEOUT" env-default:"5s"`
}

type AIConfig struct {
	LLM      LLMConfig      `yaml:"llm"      env-prefix:"AI_LLM_"`
	Embedder EmbedderConfig `yaml:"embedder" env-prefix:"AI_EMBEDDER_"`
	Reranker RerankerConfig `yaml:"reranker" env-prefix:"AI_RERANKER_"`
}

type LLMConfig struct {
	BaseURL  string        `yaml:"base_url"  env:"BASE_URL"`
	APIKey   string        `yaml:"api_key"   env:"API_KEY"`
	Model    string        `yaml:"model"     env:"MODEL"`
	JSONMode string        `yaml:"json_mode" env:"JSON_MODE" env-default:"auto"`
	Timeout  time.Duration `yaml:"timeout"   env:"TIMEOUT"   env-default:"60s"`
}

type EmbedderConfig struct {
	BaseURL    string        `yaml:"base_url"   env:"BASE_URL"`
	APIKey     string        `yaml:"api_key"    env:"API_KEY"`
	Model      string        `yaml:"model"      env:"MODEL"`
	Dimensions int           `yaml:"dimensions" env:"DIMENSIONS"`
	Timeout    time.Duration `yaml:"timeout"    env:"TIMEOUT"    env-default:"30s"`
}

type RerankerConfig struct {
	BaseURL string        `yaml:"base_url" env:"BASE_URL"`
	APIKey  string        `yaml:"api_key"  env:"API_KEY"`
	Model   string        `yaml:"model"    env:"MODEL"`
	Timeout time.Duration `yaml:"timeout"  env:"TIMEOUT"  env-default:"15s"`
}

func Load() (Config, error) {
	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		path = defaultConfigPath
	}

	var cfg Config
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("validate config %q: %w", path, err)
	}

	return cfg, nil
}

func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Postgres),
		validation.Field(&c.NATS),
		validation.Field(&c.Skills),
		validation.Field(&c.AI),
	)
}

func (c PostgresConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.DSN, validation.Required),
	)
}

func (c NATSConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.URL, validation.Required),
	)
}

func (c SkillsConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Addr, validation.Required),
		validation.Field(&c.Timeout, validation.Required, validation.Min(time.Duration(0)).Exclusive()),
	)
}

func (c AIConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.LLM),
		validation.Field(&c.Embedder),
		validation.Field(&c.Reranker),
	)
}

func (c LLMConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.BaseURL, validation.Required, is.RequestURL),
		validation.Field(&c.Model, validation.Required),
		validation.Field(&c.JSONMode, validation.In("auto", "schema", "object", "none")),
		validation.Field(&c.Timeout, validation.Required, validation.Min(time.Duration(0)).Exclusive()),
	)
}

func (c EmbedderConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.BaseURL, validation.Required, is.RequestURL),
		validation.Field(&c.Model, validation.Required),
		validation.Field(&c.Dimensions, validation.Min(0)),
		validation.Field(&c.Timeout, validation.Required, validation.Min(time.Duration(0)).Exclusive()),
	)
}

func (c RerankerConfig) Validate() error {
	enabled := c.BaseURL != ""
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.BaseURL, validation.When(enabled, is.RequestURL)),
		validation.Field(&c.Model, validation.When(enabled, validation.Required)),
		validation.Field(
			&c.Timeout,
			validation.When(enabled, validation.Required, validation.Min(time.Duration(0)).Exclusive()),
		),
	)
}
