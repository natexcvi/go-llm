package engines

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGPTSendsTemperature(t *testing.T) {
	testCases := []struct {
		name        string
		engine      *GPT
		temperature float64
	}{
		{
			name:        "default",
			engine:      NewGPTEngine("token", "gpt-4o"),
			temperature: 1,
		},
		{
			name:        "zero",
			engine:      NewGPTEngine("token", "gpt-4o").WithTemperature(0),
			temperature: 0,
		},
		{
			name:        "fraction",
			engine:      NewGPTEngine("token", "gpt-4o").WithTemperature(0.2),
			temperature: 0.2,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var request map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&request))
				w.Write([]byte(`{"choices": [{"message": {"role": "assistant", "content": "hello"}}]}`))
			}))
			defer server.Close()
			baseURL := OpenAIBaseURL
			OpenAIBaseURL = server.URL
			defer func() { OpenAIBaseURL = baseURL }()

			_, err := testCase.engine.Chat(&ChatPrompt{History: []*ChatMessage{{Role: ConvRoleUser, Text: "hi"}}})
			require.NoError(t, err)
			assert.Equal(t, testCase.temperature, request["temperature"])
		})
	}
}
