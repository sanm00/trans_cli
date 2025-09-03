package translator

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// BaiduTranslator 百度翻译器
type BaiduTranslator struct {
	appID     string
	appSecret string
	baseURL   string
}

// BaiduResponse 百度翻译响应
type BaiduResponse struct {
	From        string `json:"from"`
	To          string `json:"to"`
	TransResult []struct {
		Src string `json:"src"`
		Dst string `json:"dst"`
	} `json:"trans_result"`
	ErrorCode string `json:"error_code,omitempty"`
	ErrorMsg  string `json:"error_msg,omitempty"`
}

// NewBaiduTranslator 创建百度翻译器
func NewBaiduTranslator(appID, appSecret string) *BaiduTranslator {
	return &BaiduTranslator{
		appID:     appID,
		appSecret: appSecret,
		baseURL:   "https://fanyi-api.baidu.com/api/trans/vip/translate",
	}
}

// Translate 执行翻译
func (b *BaiduTranslator) Translate(text, fromLang, toLang string) (string, error) {
	salt := strconv.FormatInt(time.Now().Unix(), 10)
	sign := b.appID + text + salt + b.appSecret
	
	// 计算MD5
	h := md5.New()
	h.Write([]byte(sign))
	sign = fmt.Sprintf("%x", h.Sum(nil))

	// 构建请求参数
	params := url.Values{}
	params.Set("q", text)
	params.Set("from", fromLang)
	params.Set("to", toLang)
	params.Set("appid", b.appID)
	params.Set("salt", salt)
	params.Set("sign", sign)

	// 发送请求
	resp, err := http.Get(b.baseURL + "?" + params.Encode())
	if err != nil {
		return "", fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	// 解析响应
	var baiduResp BaiduResponse
	if err := json.Unmarshal(body, &baiduResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %v", err)
	}

	// 检查错误
	if baiduResp.ErrorCode != "" {
		return "", fmt.Errorf("百度翻译错误: %s - %s", baiduResp.ErrorCode, baiduResp.ErrorMsg)
	}

	if len(baiduResp.TransResult) == 0 {
		return "", fmt.Errorf("翻译结果为空")
	}

	return baiduResp.TransResult[0].Dst, nil
}
