package bedrock

import (
	"testing"

	schemas "github.com/maximhq/bifrost/core/schemas"
	"github.com/stretchr/testify/assert"
)

func TestNormalizeBedrockBaseURL(t *testing.T) {
	assert.Equal(t, "https://bedrock-proxy.example.com", normalizeBedrockBaseURL("https://bedrock-proxy.example.com/"))
	assert.Equal(t, "https://bedrock-proxy.example.com", normalizeBedrockBaseURL("  https://bedrock-proxy.example.com  "))
	assert.Empty(t, normalizeBedrockBaseURL("  "))
}

func TestBedrockRuntimeModelURL(t *testing.T) {
	provider := &BedrockProvider{
		networkConfig: schemas.NetworkConfig{},
	}

	assert.Equal(
		t,
		"https://bedrock-runtime.us-east-1.amazonaws.com/model/anthropic.claude-3-5-sonnet-20241022-v2:0/converse",
		provider.bedrockRuntimeModelURL("us-east-1", "anthropic.claude-3-5-sonnet-20241022-v2:0/converse"),
	)

	provider.networkConfig.BaseURL = "https://bedrock-proxy.example.com/"
	assert.Equal(
		t,
		"https://bedrock-proxy.example.com/anthropic.claude-3-5-sonnet-20241022-v2:0/converse-stream",
		provider.bedrockRuntimeModelURL("us-east-1", "anthropic.claude-3-5-sonnet-20241022-v2:0/converse-stream"),
	)
}
