package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server      ServerConfig      `mapstructure:"server"`
	Auth        AuthConfig        `mapstructure:"auth"`
	Datasources DatasourceConfig  `mapstructure:"datasources"`
	Analysis    AnalysisConfig    `mapstructure:"analysis"`
	IFlow       iFlowConfig       `mapstructure:"iflow"`
	Alerting    AlertingConfig    `mapstructure:"alerting"`
	Logging     LoggingConfig     `mapstructure:"logging"`
}

type ServerConfig struct {
	Port         int           `mapstructure:"port"`
	Mode         string        `mapstructure:"mode"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type AuthConfig struct {
	JWT    JWTConfig      `mapstructure:"jwt"`
	IFlow  IflowAuthConfig `mapstructure:"iflow"`
	OAuth2 OAuth2Config    `mapstructure:"oauth2"`
}

type JWTConfig struct {
	SecretKey     string        `mapstructure:"secret_key"`
	TokenDuration time.Duration `mapstructure:"token_duration"`
}

type IflowAuthConfig struct {
	Endpoint    string        `mapstructure:"endpoint"`
	AppID       string        `mapstructure:"app_id"`
	AppSecret   string        `mapstructure:"app_secret"`
	Timeout     time.Duration `mapstructure:"timeout"`
}

type OAuth2Config struct {
	Endpoint    string `mapstructure:"endpoint"`
	ClientID    string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
	RedirectURI string `mapstructure:"redirect_uri"`
	Scopes      string `mapstructure:"scopes"`
}

type DatasourceConfig struct {
	GrafanaApp              GrafanaInstanceConfig `mapstructure:"grafana-app"`
	GrafanaHardware         GrafanaInstanceConfig `mapstructure:"grafana-hardware"`
	VictoriaMetricsVmauth   VmauthConfig          `mapstructure:"victoria-metrics-vmauth"`
}

type GrafanaInstanceConfig struct {
	Type       string                `mapstructure:"type"`
	URL        string                `mapstructure:"url"`
	APIKey     string                `mapstructure:"api_key"`
	Timeout    time.Duration         `mapstructure:"timeout"`
	Enabled    bool                  `mapstructure:"enabled"`
	Datasources []GrafanaDataSource   `mapstructure:"datasources"`
}

type GrafanaDataSource struct {
	Name string `mapstructure:"name"`
	Type string `mapstructure:"type"`
	URL  string `mapstructure:"url"`
}

type VmauthConfig struct {
	Type     string        `mapstructure:"type"`
	URL      string        `mapstructure:"url"`
	Timeout  time.Duration `mapstructure:"timeout"`
	Enabled  bool          `mapstructure:"enabled"`
	Auth     VmauthAuthConfig    `mapstructure:"auth"`
}

type VmauthAuthConfig struct {
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

type AnalysisConfig struct {
	RootCause        RootCauseConfig        `mapstructure:"root_cause"`
	AnomalyDetection AnomalyDetectionConfig `mapstructure:"anomaly_detection"`
}

type RootCauseConfig struct {
	Enabled             bool    `mapstructure:"enabled"`
	ConfidenceThreshold float64 `mapstructure:"confidence_threshold"`
	MaxDepth            int     `mapstructure:"max_depth"`
}

type AnomalyDetectionConfig struct {
	Enabled    bool     `mapstructure:"enabled"`
	Algorithms []string `mapstructure:"algorithms"`
	Threshold  float64  `mapstructure:"threshold"`
}

type iFlowConfig struct {
	Enabled bool        `mapstructure:"enabled"`
	NLP     NLPConfig   `mapstructure:"nlp"`
}

type NLPConfig struct {
	Enabled       bool            `mapstructure:"enabled"`
	DefaultModel  string          `mapstructure:"default_model"`
	Models        []ModelConfig   `mapstructure:"models"`
}

type ModelConfig struct {
	Name        string  `mapstructure:"name"`
	Provider    string  `mapstructure:"provider"`    // openai, dashscope, local
	APIKey      string  `mapstructure:"api_key"`
	APIBase     string  `mapstructure:"api_base"`
	MaxTokens   int     `mapstructure:"max_tokens"`
	Temperature float64 `mapstructure:"temperature"`
	Description string  `mapstructure:"description"`
	Enabled     bool    `mapstructure:"enabled"`
}

type AlertingConfig struct {
	Enabled              bool     `mapstructure:"enabled"`
	NotificationChannels []string `mapstructure:"notification_channels"`
}

type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath("../configs")
	viper.AddConfigPath("../../configs")

	setDefaults()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "debug")

	viper.SetDefault("datasources.grafana-app.url", "http://localhost:3001")
	viper.SetDefault("datasources.grafana-app.enabled", true)

	viper.SetDefault("datasources.grafana-hardware.url", "http://localhost:3002")
	viper.SetDefault("datasources.grafana-hardware.enabled", true)

	viper.SetDefault("datasources.victoria-metrics-vmauth.url", "http://localhost:8429")
	viper.SetDefault("datasources.victoria-metrics-vmauth.enabled", true)

	viper.SetDefault("analysis.root_cause.enabled", true)
	viper.SetDefault("analysis.root_cause.confidence_threshold", 0.7)

	viper.SetDefault("analysis.anomaly_detection.enabled", true)
	viper.SetDefault("analysis.anomaly_detection.algorithms", []string{"zscore", "iqr"})

	viper.SetDefault("iflow.enabled", true)
	viper.SetDefault("iflow.nlp.enabled", true)

	viper.SetDefault("alerting.enabled", true)
}