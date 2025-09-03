package translator

import (
	"context"
	"fmt"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

type OpenaiTranslator struct {
	baseURL string
	token   string
	model   string
	prompt  string
}

func NewOpenaiTranslator(token, baseURL, model string) *OpenaiTranslator {
	return &OpenaiTranslator{
		baseURL: baseURL,
		token:   token,
		model:   model,
		prompt:  "You are a helpful assistant that translates text from one language to another.",
	}
}

func (o *OpenaiTranslator) Translate(text, fromLang, toLang string) (string, error) {
	client := openai.NewClient(
		option.WithAPIKey(o.token),
		option.WithBaseURL(o.baseURL),
	)

	prompt := fmt.Sprintf("Translate the following text from %s to %s: %s", fromLang, toLang, text)

	chatCompletion, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
			openai.SystemMessage(o.prompt),
		},
		Model: o.model,
	})
	if err != nil {
		return "", err
	}

	return chatCompletion.Choices[0].Message.Content, nil
}
