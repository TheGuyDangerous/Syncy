import type { AiKind } from "../../lib/api";

export const AI_PROVIDERS: { value: AiKind; label: string; defaultUrl: string; needsKey: boolean }[] = [
  { value: "openai", label: "OpenAI", defaultUrl: "https://api.openai.com/v1", needsKey: true },
  { value: "anthropic", label: "Anthropic", defaultUrl: "https://api.anthropic.com/v1", needsKey: true },
  {
    value: "gemini",
    label: "Google Gemini",
    defaultUrl: "https://generativelanguage.googleapis.com/v1beta",
    needsKey: true,
  },
  { value: "openrouter", label: "OpenRouter", defaultUrl: "https://openrouter.ai/api/v1", needsKey: true },
  { value: "ollama", label: "Ollama (local)", defaultUrl: "http://localhost:11434/v1", needsKey: false },
  { value: "lmstudio", label: "LM Studio (local)", defaultUrl: "http://localhost:1234/v1", needsKey: false },
  { value: "custom", label: "Custom (OpenAI-compatible)", defaultUrl: "", needsKey: false },
];
