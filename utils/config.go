package utils

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	configFile    = ".trans_cli.yaml"
	ProviderBaidu = "baidu"
	ProviderAI    = "ai"
)

// BaiduConfig 百度翻译配置
type BaiduConfig struct {
	AppID     string `yaml:"app_id"`
	AppSecret string `yaml:"app_secret"`
}

// AIConfig AI配置
type AIConfig struct {
	BaseURL string `yaml:"base_url"`
	Token   string `yaml:"token"`
	Model   string `yaml:"model"`
}

// Config 配置结构体
type Config struct {
	Provider string      `yaml:"provider"`
	Baidu    BaiduConfig `yaml:"baidu"`
	AI       AIConfig    `yaml:"ai"`
}

// ConfigManager 配置管理器
type ConfigManager struct {
	ConfigPath string
	Config     *Config
}

// NewConfigManager 创建配置管理器
func NewConfigManager() (*ConfigManager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("获取用户目录失败: %v", err)
	}

	cm := &ConfigManager{
		ConfigPath: filepath.Join(home, configFile),
		Config:     &Config{},
	}

	// 如果配置文件存在，则加载配置
	if cm.IsConfigExists() {
		if err := cm.LoadConfig(); err != nil {
			return nil, fmt.Errorf("加载配置失败: %v", err)
		}
	} else {
		return nil, fmt.Errorf("配置文件不存在")
	}

	return cm, nil
}

func (cm *ConfigManager) UsedBaidu() bool {
	return cm.Config.Provider == ProviderBaidu
}

func (cm *ConfigManager) UsedAI() bool {
	return cm.Config.Provider == ProviderAI
}

// LoadConfig 加载配置文件到结构体
func (cm *ConfigManager) LoadConfig() error {
	// 重置 viper 配置，避免之前的配置影响
	viper.Reset()

	// 设置viper配置
	viper.SetConfigFile(cm.ConfigPath)
	viper.SetConfigType("yaml")

	// 设置环境变量前缀（可选）
	viper.SetEnvPrefix("TRANS_CLI")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 手动设置所有配置值，确保能正确获取
	cm.Config.Provider = viper.GetString("provider")
	cm.Config.AI.BaseURL = viper.GetString("ai.base_url")
	cm.Config.AI.Token = viper.GetString("ai.token")
	cm.Config.AI.Model = viper.GetString("ai.model")
	cm.Config.Baidu.AppID = viper.GetString("baidu.app_id")
	cm.Config.Baidu.AppSecret = viper.GetString("baidu.app_secret")

	return nil
}

// SaveConfig 保存配置结构体到文件
func (cm *ConfigManager) SaveConfig() error {
	// 确保配置目录存在
	configDir := filepath.Dir(cm.ConfigPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %v", err)
	}

	// 将结构体写入viper
	viper.Set("provider", cm.Config.Provider)
	viper.Set("baidu.app_id", cm.Config.Baidu.AppID)
	viper.Set("baidu.app_secret", cm.Config.Baidu.AppSecret)
	viper.Set("ai.base_url", cm.Config.AI.BaseURL)
	viper.Set("ai.token", cm.Config.AI.Token)
	viper.Set("ai.model", cm.Config.AI.Model)

	// 保存到文件
	if err := viper.WriteConfigAs(cm.ConfigPath); err != nil {
		return fmt.Errorf("保存配置文件失败: %v", err)
	}

	return nil
}

// CreateDefaultConfig 创建默认配置
func (cm *ConfigManager) CreateDefaultConfig() error {
	// 设置默认值
	cm.Config.Provider = ""
	cm.Config.Baidu.AppID = ""
	cm.Config.Baidu.AppSecret = ""
	cm.Config.AI.BaseURL = ""
	cm.Config.AI.Token = ""
	cm.Config.AI.Model = ""

	// 保存配置
	return cm.SaveConfig()
}

// ValidateConfig 校验配置
func (cm *ConfigManager) ValidateConfig() ([]string, []string) {
	errors := []string{}
	warnings := []string{}

	// 检查配置文件是否存在
	if _, err := os.Stat(cm.ConfigPath); os.IsNotExist(err) {
		errors = append(errors, "配置文件不存在，请先运行 'config init'")
		return errors, warnings
	}

	// 检查必要的配置项
	provider := cm.Config.Provider

	// 检查提供商
	if provider == "" {
		errors = append(errors, "未设置翻译提供商 (provider)")
	} else if !cm.UsedBaidu() && !cm.UsedAI() {
		errors = append(errors, fmt.Sprintf("不支持的翻译提供商: %s", provider))
	}

	// 根据提供商检查相应配置
	if cm.UsedBaidu() {
		if cm.Config.Baidu.AppID == "" {
			errors = append(errors, "百度翻译需要设置 App ID (baidu.app_id)")
		}
		if cm.Config.Baidu.AppSecret == "" {
			errors = append(errors, "百度翻译需要设置 App Secret (baidu.app_secret)")
		}
	} else if cm.UsedAI() {
		if cm.Config.AI.Token == "" {
			errors = append(errors, "AI服务需要设置 Token (ai.token)")
		}
		if cm.Config.AI.BaseURL == "" {
			warnings = append(warnings, "未设置AI Base URL，将使用默认值")
		}
		if cm.Config.AI.Model == "" {
			warnings = append(warnings, "未设置AI模型，将使用默认值")
		}
	}

	return errors, warnings
}

// GetConfigPath 获取配置文件路径
func (cm *ConfigManager) GetConfigPath() string {
	return cm.ConfigPath
}

// IsConfigExists 检查配置文件是否存在
func (cm *ConfigManager) IsConfigExists() bool {
	_, err := os.Stat(cm.ConfigPath)
	return !os.IsNotExist(err)
}

// BackupConfig 备份配置文件
func (cm *ConfigManager) BackupConfig() error {
	if !cm.IsConfigExists() {
		return fmt.Errorf("配置文件不存在，无法备份")
	}

	backupPath := cm.ConfigPath + ".backup"
	return os.Rename(cm.ConfigPath, backupPath)
}

// RestoreConfig 恢复配置文件
func (cm *ConfigManager) RestoreConfig() error {
	backupPath := cm.ConfigPath + ".backup"
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("备份文件不存在")
	}

	return os.Rename(backupPath, cm.ConfigPath)
}

// SetConfig 设置配置项
func (cm *ConfigManager) SetConfig(key, value string) error {
	// 验证配置项
	validKeys := map[string]bool{
		"provider":         true,
		"baidu.app_id":     true,
		"baidu.app_secret": true,
		"ai.base_url":      true,
		"ai.token":         true,
		"ai.model":         true,
	}

	if !validKeys[key] {
		return fmt.Errorf("无效的配置项: %s", key)
	}

	// 更新结构体
	switch key {
	case "provider":
		cm.Config.Provider = value
	case "baidu.app_id":
		cm.Config.Baidu.AppID = value
	case "baidu.app_secret":
		cm.Config.Baidu.AppSecret = value
	case "ai.base_url":
		cm.Config.AI.BaseURL = value
	case "ai.token":
		cm.Config.AI.Token = value
	case "ai.model":
		cm.Config.AI.Model = value
	}

	// 保存到文件
	return cm.SaveConfig()
}

// GetConfig 获取配置项
func (cm *ConfigManager) GetConfig(key string) string {
	switch key {
	case "provider":
		return cm.Config.Provider
	case "baidu.app_id":
		return cm.Config.Baidu.AppID
	case "baidu.app_secret":
		return cm.Config.Baidu.AppSecret
	case "ai.base_url":
		return cm.Config.AI.BaseURL
	case "ai.token":
		return cm.Config.AI.Token
	case "ai.model":
		return cm.Config.AI.Model
	default:
		return ""
	}
}

// MaskString 掩码字符串
func (cm *ConfigManager) MaskString(s string) string {
	if len(s) <= 4 {
		return "****"
	}
	return s[:4] + "****"
}
