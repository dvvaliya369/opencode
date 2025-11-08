package models

const (
	ProviderCoded ModelProvider = "coded"

	// Coded models
	CodedClaude37Sonnet ModelID = "coded.claude-3.7-sonnet"
	CodedClaude4Sonnet  ModelID = "coded.claude-4-sonnet"
	CodedGPT41          ModelID = "coded.gpt-4.1"
	CodedGPT41Mini      ModelID = "coded.gpt-4.1-mini"
	CodedO1             ModelID = "coded.o1"
	CodedO1Mini         ModelID = "coded.o1-mini"
	CodedGemini25Pro    ModelID = "coded.gemini-2.5-pro"
	CodedGemini20Flash  ModelID = "coded.gemini-2.0-flash"
)

// Coded models available through Coded's API
var CodedModels = map[ModelID]Model{
	CodedClaude37Sonnet: {
		ID:                  CodedClaude37Sonnet,
		Name:                "Coded Claude 3.7 Sonnet",
		Provider:            ProviderCoded,
		APIModel:            "claude-3-7-sonnet-latest",
		CostPer1MIn:         3.0,
		CostPer1MInCached:   3.75,
		CostPer1MOutCached:  0.30,
		CostPer1MOut:        15.0,
		ContextWindow:       200000,
		DefaultMaxTokens:    50000,
		CanReason:           true,
		SupportsAttachments: true,
	},
	CodedClaude4Sonnet: {
		ID:                  CodedClaude4Sonnet,
		Name:                "Coded Claude 4 Sonnet",
		Provider:            ProviderCoded,
		APIModel:            "claude-sonnet-4-20250514",
		CostPer1MIn:         3.0,
		CostPer1MInCached:   3.75,
		CostPer1MOutCached:  0.30,
		CostPer1MOut:        15.0,
		ContextWindow:       200000,
		DefaultMaxTokens:    50000,
		CanReason:           true,
		SupportsAttachments: true,
	},
	CodedGPT41: {
		ID:                  CodedGPT41,
		Name:                "Coded GPT 4.1",
		Provider:            ProviderCoded,
		APIModel:            "gpt-4.1",
		CostPer1MIn:         2.00,
		CostPer1MInCached:   0.50,
		CostPer1MOutCached:  0.0,
		CostPer1MOut:        8.00,
		ContextWindow:       1_047_576,
		DefaultMaxTokens:    20000,
		SupportsAttachments: true,
	},
	CodedGPT41Mini: {
		ID:                  CodedGPT41Mini,
		Name:                "Coded GPT 4.1 Mini",
		Provider:            ProviderCoded,
		APIModel:            "gpt-4.1-mini",
		CostPer1MIn:         0.40,
		CostPer1MInCached:   0.10,
		CostPer1MOutCached:  0.0,
		CostPer1MOut:        1.60,
		ContextWindow:       200_000,
		DefaultMaxTokens:    20000,
		SupportsAttachments: true,
	},
	CodedO1: {
		ID:                  CodedO1,
		Name:                "Coded O1",
		Provider:            ProviderCoded,
		APIModel:            "o1",
		CostPer1MIn:         15.00,
		CostPer1MInCached:   7.50,
		CostPer1MOutCached:  0.0,
		CostPer1MOut:        60.00,
		ContextWindow:       200_000,
		DefaultMaxTokens:    50000,
		CanReason:           true,
		SupportsAttachments: true,
	},
	CodedO1Mini: {
		ID:                  CodedO1Mini,
		Name:                "Coded O1 Mini",
		Provider:            ProviderCoded,
		APIModel:            "o1-mini",
		CostPer1MIn:         1.10,
		CostPer1MInCached:   0.55,
		CostPer1MOutCached:  0.0,
		CostPer1MOut:        4.40,
		ContextWindow:       128_000,
		DefaultMaxTokens:    50000,
		CanReason:           true,
		SupportsAttachments: true,
	},
	CodedGemini25Pro: {
		ID:                  CodedGemini25Pro,
		Name:                "Coded Gemini 2.5 Pro",
		Provider:            ProviderCoded,
		APIModel:            "gemini-2.5-pro",
		CostPer1MIn:         0.0,
		CostPer1MInCached:   0.0,
		CostPer1MOutCached:  0.0,
		CostPer1MOut:        0.0,
		ContextWindow:       128_000,
		DefaultMaxTokens:    64000,
		SupportsAttachments: true,
	},
	CodedGemini20Flash: {
		ID:                  CodedGemini20Flash,
		Name:                "Coded Gemini 2.0 Flash",
		Provider:            ProviderCoded,
		APIModel:            "gemini-2.0-flash",
		CostPer1MIn:         0.1,
		CostPer1MInCached:   0.0,
		CostPer1MOutCached:  0.025,
		CostPer1MOut:        0.4,
		ContextWindow:       1_000_000,
		DefaultMaxTokens:    8192,
		SupportsAttachments: true,
	},
}
