package ai

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"google.golang.org/genai"
)

// Client wraps the Google GenAI SDK and exposes a high-level ReviewCode method.
type Client struct {
	sdk   *genai.Client
	model string
}

// NewClient creates an authenticated Gemini client.
//
// It expects the GEMINI_API_KEY environment variable to be set (loaded via
// godotenv earlier in the lifecycle).  modelName should be a valid Gemini
// model identifier, e.g. "gemini-2.0-flash" or "gemini-2.5-pro".
func NewClient(ctx context.Context, modelName string) (*Client, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY is not set — add it to your .env file")
	}

	sdk, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &Client{sdk: sdk, model: modelName}, nil
}

// ReviewCode sends the diff to the configured Gemini model and returns the
// model's architectural review as a string.
//
// If the diff is small enough to fit in a single request it is sent as-is.
// Large diffs are automatically chunked and each chunk is reviewed
// independently; their responses are concatenated with clear separators.
func (c *Client) ReviewCode(ctx context.Context, diff string) (string, error) {
	chunks := ChunkDiff(diff, DefaultMaxTokens)

	var results []string

	for i, chunk := range chunks {
		reviewCtx, cancel := context.WithTimeout(ctx, 30*time.Second)

		userPrompt := chunk
		if len(chunks) > 1 {
			userPrompt = fmt.Sprintf("[Chunk %d/%d]\n\n%s", i+1, len(chunks), chunk)
		}

		resp, err := c.sdk.Models.GenerateContent(
			reviewCtx,
			c.model,
			genai.Text(userPrompt),
			&genai.GenerateContentConfig{
				SystemInstruction: genai.NewContentFromText(SystemPrompt, "user"),
			},
		)
		cancel()

		if err != nil {
			return "", fmt.Errorf("Gemini API error (chunk %d/%d): %w", i+1, len(chunks), err)
		}

		text := resp.Text()
		if text == "" {
			text = "(no response from model)"
		}
		results = append(results, text)
	}

	return strings.Join(results, "\n\n---\n\n"), nil
}
