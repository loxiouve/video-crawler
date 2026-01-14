package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// Config 全局配置结构
type Config struct {
	Account  AccountConfig  `mapstructure:"account"`
	Crawler  CrawlerConfig  `mapstructure:"crawler"`
	Download DownloadConfig `mapstructure:"download"`
	Log      LogConfig      `mapstructure:"log"`
	Proxy    ProxyConfig    `mapstructure:"proxy"`
}

// AccountConfig 账号配置
type AccountConfig struct {
	Email    string `mapstructure:"email"`
	Password string `mapstructure:"password"`
}

// CrawlerConfig 爬虫配置
type CrawlerConfig struct {
	Concurrent int  `mapstructure:"concurrent"`
	Delay      int  `mapstructure:"delay"`
	Timeout    int  `mapstructure:"timeout"`
	Retry      int  `mapstructure:"retry"`
	UseBrowser bool `mapstructure:"use_browser"`
}

// DownloadConfig 下载配置
type DownloadConfig struct {
	Path      string `mapstructure:"path"`
	ChunkSize int    `mapstructure:"chunk_size"`
	Resume    bool   `mapstructure:"resume"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level string `mapstructure:"level"`
	Path  string `mapstructure:"path"`
}

// ProxyConfig 代理配置
type ProxyConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	URL     string `mapstructure:"url"`
}

var GlobalConfig *Config

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	if configPath == "" {
		configPath = "./config/config.yaml"
	}

	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// 设置默认值
	setDefaults()

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 创建必要的目录
	if err := createDirs(&config); err != nil {
		return nil, err
	}

	GlobalConfig = &config
	return &config, nil
}

// setDefaults 设置默认配置
func setDefaults() {
	viper.SetDefault("crawler.concurrent", 3)
	viper.SetDefault("crawler.delay", 2)
	viper.SetDefault("crawler.timeout", 30)
	viper.SetDefault("crawler.retry", 3)
	viper.SetDefault("crawler.use_browser", true)
	viper.SetDefault("download.path", "./downloads")
	viper.SetDefault("download.chunk_size", 1048576)
	viper.SetDefault("download.resume", true)
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.path", "./logs")
	viper.SetDefault("proxy.enabled", false)
}

// createDirs 创建必要的目录
func createDirs(config *Config) error {
	dirs := []string{
		config.Download.Path,
		config.Log.Path,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("创建目录 %s 失败: %w", dir, err)
		}
	}

	return nil
}
