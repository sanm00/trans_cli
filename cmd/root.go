package cmd

import (
	"fmt"
	"unicode"

	"trans_cli/translator"
	"trans_cli/utils"

	"github.com/spf13/cobra"
)

var (
	toLang   string
	provider string
)

// 语言映射表
var languageMap = map[string]string{
	"auto": "自动检测",
	"cht":  "繁体中文",
	"chs":  "简体中文",
	"zh":   "中文",
	"en":   "英文",
	"ja":   "日文",
	"ko":   "韩文",
	"fr":   "法文",
	"de":   "德文",
	"es":   "西班牙文",
	"ru":   "俄文",
	"it":   "意大利文",
	"pt":   "葡萄牙文",
	"ar":   "阿拉伯文",
}

var rootCmd = &cobra.Command{
	Use:   "trans [文本]",
	Short: "一个支持多种翻译接口的CLI工具",
	Long: `
一个支持多种翻译接口的CLI工具，支持百度翻译和AI翻译。

使用示例:
  trans "你好"          # 中文翻译成英文
  trans "hello"         # 英文翻译成中文`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// 如果没有参数，显示帮助信息
		if len(args) == 0 {
			return cmd.Help()
		}

		text := args[0]

		cm, err := utils.NewConfigManager()
		if err != nil {
			return fmt.Errorf("创建配置管理器失败: %v", err)
		}

		// 检查配置文件是否存在
		if !cm.IsConfigExists() {
			return fmt.Errorf("配置文件不存在, 请先运行 'config init' 初始化配置")
		}

		if provider != "" {
			cm.Config.Provider = provider
		}

		// 校验配置
		errors, _ := cm.ValidateConfig()
		if len(errors) > 0 {
			return fmt.Errorf("配置错误: %s, 请运行 'config validate' 查看详情", errors[0])
		}

		fromLang := "auto" // 始终使用自动检测

		// 处理目标语言参数
		targetLang := toLang
		if targetLang == "" {
			// 检查是否有-l参数
			if langFlag, _ := cmd.Flags().GetString("lang"); langFlag != "" {
				targetLang = langFlag
			} else {
				// 如果没有指定目标语言，根据输入智能判断
				targetLang = detectTargetLanguage(text)
			}
		}

		// 创建翻译器
		trans, err := translator.NewTranslator(cm.Config)
		if err != nil {
			return fmt.Errorf("创建翻译器失败: %v", err)
		}

		// 执行翻译
		result, err := trans.Translate(text, fromLang, targetLang)
		if err != nil {
			return fmt.Errorf("翻译失败: %v", err)
		}

		// 渲染翻译结果
		fromLangName := getLanguageName("auto")
		targetLangName := getLanguageName(targetLang)
		renderTranslationResult(cm.Config.Provider, result, fromLangName, targetLangName)

		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&toLang, "lang", "l", "", "目标语言 (简写)")
	rootCmd.PersistentFlags().StringVarP(&provider, "provider", "p", "", "翻译提供商 (简写)")
}

// detectTargetLanguage 智能检测目标语言
func detectTargetLanguage(text string) string {
	// 检查是否包含中文字符
	hasChinese := false
	hasEnglish := false

	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			hasChinese = true
		} else if unicode.IsLetter(r) && unicode.Is(unicode.Latin, r) {
			hasEnglish = true
		}
	}

	// 如果包含中文，翻译成英文
	if hasChinese {
		return "en"
	}
	// 如果包含英文，翻译成中文
	if hasEnglish {
		return "zh"
	}

	// 默认翻译成中文
	return "zh"
}

// getLanguageName 获取语言的显示名称
func getLanguageName(langCode string) string {
	if name, exists := languageMap[langCode]; exists {
		return name
	}
	return langCode
}

func renderTranslationResult(provider, result, fromLangName, targetLangName string) {
	fmt.Printf("🌐 %s 翻译 | %s → %s\n", provider, fromLangName, targetLangName)
	fmt.Printf("%s\n", result)
}
