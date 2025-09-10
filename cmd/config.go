package cmd

import (
	"fmt"

	"trans_cli/utils"

	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "管理配置文件",
	Long:  `查看、设置、初始化和校验翻译工具的配置`,
}

var showConfigCmd = &cobra.Command{
	Use:   "show",
	Short: "显示当前配置",
	Run: func(cmd *cobra.Command, args []string) {
		cm, err := utils.NewConfigManager()
		if err != nil {
			fmt.Printf("创建配置管理器失败: %v\n", err)
			return
		}

		fmt.Println("当前配置:")
		fmt.Printf("  翻译提供商: %s\n", cm.Config.Provider)

		if cm.UsedBaidu() {
			fmt.Printf("  百度 App ID: %s\n", cm.MaskString(cm.Config.Baidu.AppID))
			fmt.Printf("  百度 App Secret: %s\n", cm.MaskString(cm.Config.Baidu.AppSecret))
		} else if cm.UsedAI() {
			fmt.Printf("  AI Base URL: %s\n", cm.Config.AI.BaseURL)
			fmt.Printf("  AI Token: %s\n", cm.MaskString(cm.Config.AI.Token))
			fmt.Printf("  AI 模型: %s\n", cm.Config.AI.Model)
		}
	},
}

var setConfigCmd = &cobra.Command{
	Use:   "set [key] [value]",
	Short: "设置配置项",
	Long: `设置翻译工具的配置项。

支持的配置项:
  provider          - 翻译提供商 (baidu 或 ai)
  baidu.app_id      - 百度翻译 App ID
  baidu.app_secret  - 百度翻译 App Secret
  ai.base_url       - AI服务的基础URL
  ai.token          - AI服务的访问令牌
  ai.model          - AI模型名称

使用示例:
  config set provider baidu
  config set baidu.app_id your_app_id
  config set baidu.app_secret your_app_secret
  config set ai.token your_ai_token
  config set ai.base_url https://api.openai.com/v1
  config set ai.model gpt-3.5-turbo

注意: 设置配置后会自动保存到配置文件`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		value := args[1]

		cm, err := utils.NewConfigManager()
		if err != nil {
			return fmt.Errorf("创建配置管理器失败: %v", err)
		}

		if err := cm.SetConfig(key, value); err != nil {
			return err
		}

		fmt.Printf("配置已保存: %s = %s\n", key, value)
		return nil
	},
}

var initConfigCmd = &cobra.Command{
	Use:   "init",
	Short: "初始化配置文件",
	Long:  `创建默认配置文件并引导用户完成初始配置`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cm, err := utils.NewConfigManager()
		if err != nil {
			return err
		}

		// 检查配置文件是否已存在
		if cm.IsConfigExists() {
			fmt.Printf("配置文件已存在: %s\n", cm.ConfigPath)
			fmt.Println("是否要重新初始化? (y/N): ")

			var response string
			fmt.Scanln(&response)
			if response != "y" && response != "Y" {
				fmt.Println("取消初始化")
				return nil
			}
		}

		// 创建默认配置
		if err := cm.CreateDefaultConfig(); err != nil {
			return err
		}

		fmt.Printf("配置文件已创建: %s\n", cm.ConfigPath)
		fmt.Println("请使用以下命令配置:")
		fmt.Println("  百度翻译:")
		fmt.Println("    config set baidu.app_id your_app_id")
		fmt.Println("    config set baidu.app_secret your_app_secret")
		fmt.Println("  AI:")
		fmt.Println("    config set ai.token your_token")
		fmt.Println("    config set ai.base_url your_base_url")
		fmt.Println("    config set ai.model your_model")

		return nil
	},
}

var validateConfigCmd = &cobra.Command{
	Use:   "validate",
	Short: "校验配置文件",
	Long:  `检查配置文件的有效性和完整性`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cm, err := utils.NewConfigManager()
		if err != nil {
			return err
		}

		fmt.Println("正在校验配置...")

		errors, warnings := cm.ValidateConfig()

		// 输出校验结果
		if len(errors) == 0 && len(warnings) == 0 {
			fmt.Println("✅ 配置校验通过")

			fmt.Printf("   翻译提供商: %s\n", cm.Config.Provider)

			if cm.UsedBaidu() {
				fmt.Printf("   百度 App ID: %s\n", cm.MaskString(cm.Config.Baidu.AppID))
				fmt.Printf("   百度 App Secret: %s\n", cm.MaskString(cm.Config.Baidu.AppSecret))
			} else if cm.UsedAI() {
				fmt.Printf("   AI Base URL: %s\n", cm.Config.AI.BaseURL)
				fmt.Printf("   AI Token: %s\n", cm.MaskString(cm.Config.AI.Token))
				fmt.Printf("   AI 模型: %s\n", cm.Config.AI.Model)
			}
		} else {
			if len(errors) > 0 {
				fmt.Println("❌ 配置错误:")
				for _, err := range errors {
					fmt.Printf("   - %s\n", err)
				}
			}

			if len(warnings) > 0 {
				fmt.Println("⚠️  配置警告:")
				for _, warning := range warnings {
					fmt.Printf("   - %s\n", warning)
				}
			}

			fmt.Println("\n请使用以下命令修复配置:")
			fmt.Println("  config set provider baidu")
			if cm.UsedBaidu() {
				fmt.Println("  config set baidu.app_id your_app_id")
				fmt.Println("  config set baidu.app_secret your_app_secret")
			} else if cm.UsedAI() {
				fmt.Println("  config set ai.token your_token")
				fmt.Println("  config set ai.base_url your_base_url")
				fmt.Println("  config set ai.model your_model")
			}
		}

		return nil
	},
}

func init() {
	configCmd.AddCommand(showConfigCmd)
	configCmd.AddCommand(setConfigCmd)
	configCmd.AddCommand(initConfigCmd)
	configCmd.AddCommand(validateConfigCmd)
	rootCmd.AddCommand(configCmd)
}
