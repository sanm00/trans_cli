package translator

import (
	"fmt"
	"trans_cli/utils"
)

// Translator 翻译器接口
type Translator interface {
	Translate(text, fromLang, toLang string) (string, error)
}

// NewTranslator 创建翻译器实例
func NewTranslator(config *utils.Config) (Translator, error) {
	switch config.Provider {
	case utils.ProviderBaidu:
		if config.Baidu.AppID == "" || config.Baidu.AppSecret == "" {
			return nil, fmt.Errorf("百度翻译需要提供 api_key 和 secret_key")
		}
		return NewBaiduTranslator(config.Baidu.AppID, config.Baidu.AppSecret), nil
	case utils.ProviderAI:
		if config.AI.Token == "" {
			return nil, fmt.Errorf("AI翻译需要提供 api_key")
		}
		return NewOpenaiTranslator(config.AI.Token, config.AI.BaseURL, config.AI.Model), nil
	default:
		return nil, fmt.Errorf("不支持的翻译提供商: %s", config.Provider)
	}
}
