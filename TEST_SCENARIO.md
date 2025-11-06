# Test Scenario for GitHub Issue #295: OpenRouter Support Fix

## Problem Description
When a user has:
1. `ANTHROPIC_API_KEY` environment variable set
2. Anthropic provider explicitly disabled in config: `"anthropic": { "disabled": true }`
3. OpenRouter provider enabled with API key
4. Models configured to use OpenRouter

The application would fail with: `Error: provider anthropic is not enabled`

## Root Cause
The configuration loading logic in `internal/config/config.go` was not respecting the explicit `disabled: true` flag in the config file. When environment variables were present, the code would automatically enable those providers and set them as defaults, ignoring the user's explicit configuration.

## Solution Implemented

### Changes Made

1. **Modified `setProviderDefaults()` function** (lines ~299-380)
   - Added check for `!viper.GetBool("providers.<provider>.disabled")` before setting default models
   - This ensures that providers explicitly disabled in config are not used for defaults
   - Applied to all providers: copilot, anthropic, openai, gemini, groq, openrouter, xai, bedrock, azure, vertexai

2. **Added `isProviderDisabled()` helper function** (lines ~643-651)
   - Checks if a provider is explicitly disabled in the loaded config
   - Returns false if config is not loaded yet (during initialization)
   - Used by `setDefaultModelForAgent()` function

3. **Modified `setDefaultModelForAgent()` function** (lines ~673-820)
   - Added `!isProviderDisabled(models.Provider<Name>)` check before setting fallback models
   - Ensures that when validation falls back to environment-based defaults, it still respects disabled flags
   - Applied to all providers in the fallback chain

## Test Configuration

The fix can be tested with the following configuration:

```json
{
  "data": {},
  "providers": {
    "anthropic": {
      "apiKey": "",
      "disabled": true
    },
    "openrouter": {
      "apiKey": "your-openrouter-api-key",
      "disabled": false
    }
  },
  "agents": {
    "coder": {
      "model": "openrouter.claude-3.7-sonnet",
      "maxTokens": 200000,
      "reasoningEffort": ""
    },
    "task": {
      "model": "openrouter.claude-3.7-sonnet",
      "maxTokens": 200000,
      "reasoningEffort": ""
    },
    "title": {
      "model": "openrouter.claude-3.5-haiku",
      "maxTokens": 80,
      "reasoningEffort": ""
    }
  },
  "tui": {
    "theme": "opencode"
  },
  "shell": {},
  "autoCompact": true
}
```

## Expected Behavior After Fix

With the fix applied:
1. Even if `ANTHROPIC_API_KEY` environment variable is set, the Anthropic provider will remain disabled
2. OpenRouter will be used as the provider since it's explicitly enabled
3. The application will start successfully with OpenRouter models
4. No "provider anthropic is not enabled" error will occur

## Additional Notes

### Important Model ID Correction
The user's original config used `"anthropic/claude-opus-4"` which is not a valid model ID. The correct OpenRouter model IDs are:
- `openrouter.claude-3.7-sonnet` (for Claude 3.7 Sonnet)
- `openrouter.claude-4-sonnet` (for Claude 4 Sonnet)
- `openrouter.claude-3.5-haiku` (for Claude 3.5 Haiku)

See `internal/llm/models/openrouter.go` for the complete list of supported OpenRouter models.

### Configuration Priority
The fix maintains the following priority order:
1. Explicit model configuration in `agents` section
2. Provider disabled flags are always respected
3. Environment variables provide API keys but don't override disabled flags
4. Default models are only set for enabled providers

## Files Modified
- `internal/config/config.go` - Main configuration logic
  - `setProviderDefaults()` - Added disabled checks
  - `isProviderDisabled()` - New helper function
  - `setDefaultModelForAgent()` - Added disabled checks
