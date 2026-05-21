package bedrock

import (
	"fmt"
	"strings"
)

// normalizeBedrockBaseURL trims whitespace and trailing slashes from a configured
// Bedrock-compatible proxy base URL.
func normalizeBedrockBaseURL(baseURL string) string {
	return strings.TrimRight(strings.TrimSpace(baseURL), "/")
}

// bedrockRuntimeModelURL returns the invoke URL for Bedrock Runtime Converse requests.
// When NetworkConfig.BaseURL is set, requests are sent to {baseURL}/model/{path}
// instead of the regional AWS endpoint. This supports Bedrock-compatible proxies
// that authenticate via bearer tokens (Key.Value) rather than SigV4.
func (provider *BedrockProvider) bedrockRuntimeModelURL(region, path string) string {
	if baseURL := normalizeBedrockBaseURL(provider.networkConfig.BaseURL); baseURL != "" {
		return fmt.Sprintf("%s/%s", baseURL, path)
	}
	return fmt.Sprintf("https://bedrock-runtime.%s.amazonaws.com/model/%s", region, path)
}
