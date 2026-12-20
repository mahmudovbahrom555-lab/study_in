package openai

import "regexp"

// Model identifiers used across the AI layer.
const (
	ModelGPT4oMini  = "gpt-4o-mini"
	ModelGPT4o      = "gpt-4o"
	ModelGPT6Luna   = "gpt-6-luna"
	ModelGPT62Sol   = "gpt-6.2-sol"
	ModelEmbedSmall = "text-embedding-3-small"
	ModelWhisper1   = "whisper-1"
	ModelTTS1       = "tts-1"
	ModelDallE3     = "dall-e-3"
)

// Cost per 1 million tokens in USD, [input, output]. gpt-4o — mid-2025;
// the rest from developers.openai.com/api/docs/pricing on 2026-12-20.
var costPer1MTokens = map[string][2]float64{
	ModelGPT4oMini:  {0.15, 0.60},
	ModelGPT4o:      {5.00, 15.00},
	ModelGPT6Luna:   {0.10, 0.50},
	ModelGPT62Sol:   {2.00, 10.00},
	ModelEmbedSmall: {0.02, 0.00},
}

// datedModel — снимок модели с датой: OpenAI отвечает «gpt-4o-mini-2024-07-18»
// на запрос «gpt-4o-mini».
var datedModel = regexp.MustCompile(`-\d{4}-\d{2}-\d{2}$`)

// CalcCostUSD returns the cost in USD for the given token counts. model may be
// the dated name from a response.
func CalcCostUSD(model string, tokensIn, tokensOut int) float64 {
	prices, ok := costPer1MTokens[model]
	if !ok {
		prices, ok = costPer1MTokens[datedModel.ReplaceAllString(model, "")]
	}
	if !ok {
		return 0
	}
	return float64(tokensIn)/1_000_000*prices[0] + float64(tokensOut)/1_000_000*prices[1]
}
