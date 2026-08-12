# Audit LLM endpoint facts (MiniMax / OpenAI-compatible)

Resolves #4. Part of map #1. Verified against official MiniMax platform docs and OpenAI API docs, August 2026.

## 1. MiniMax current API

**OpenAI-compatible chat completions: yes.**

- Global base URL: `https://api.minimax.io/v1` — <https://platform.minimax.io/docs/api-reference/text-openai-api>
- China base URL: `https://api.minimaxi.com/v1` — <https://platform.minimax.io/docs/api-reference/api-overview>
- Endpoint: `POST /v1/chat/completions` — <https://platform.minimax.io/docs/api-reference/text-chat-openai>
- Auth: `Authorization: Bearer <MINIMAX_API_KEY>`; spec declares `bearerFormat: JWT` — <https://platform.minimax.io/docs/api-reference/models/openai/list-models>

**Models via the OpenAI-compat route** (<https://platform.minimax.io/docs/guides/text-generation>):

| Model | Context | Notes |
|---|---|---|
| `MiniMax-M3` | 1,000,000 | Latest (2026-06-01); multimodal; thinking **on by default** |
| `MiniMax-M2.7` / `M2.5` / `M2.1` / `M2` | 204,800 | Agentic; thinking **cannot be disabled** |
| `*-highspeed` variants | 204,800 | Same quality, ~2× price |

**Pricing** (≤512k input tier, post-2026-06-15 50% cut — <https://platform.minimax.io/docs/guides/pricing-paygo>):

- M3 standard: **$0.30/M in, $1.20/M out, $0.06/M cache read**
- M3 priority (`service_tier=priority`): 1.5× standard
- M3 >512k input: $0.60 in / $2.40 out
- M2.x: $0.30 in / $1.20 out / $0.03–0.06 cache read

## 2. Provider interface & OpenAI-compat quirks

**Minimal OpenAI-compat contract:** `POST {base}/chat/completions`, Bearer auth, `{model, messages, stream?, temperature?, max_completion_tokens?}`, response `choices[0].message.content` + `usage.{prompt,completion,total}_tokens`.

**MiniMax-specific quirks:**

1. **Thinking default ON for M3** → response embeds `<think>…` inside `message.content`. Opt out via `extra_body={"thinking":{"type":"disabled"}}` (M3 only; M2.x ignores it).
2. **Non-standard `reasoning_split` boolean** → either parses `<think>` tags from `content` (default) or returns a `reasoning_details` array (`true`). Not the `reasoning_content` string used by DeepSeek/Qwen/Volcengine/Moonshot.
3. Use `max_completion_tokens`, not legacy `max_tokens`, for M3.
4. Only `n=1` supported.
5. **Tokenizer ≠ OpenAI's** — same text yields different token counts; measured cost drifts even at fixed rates.
6. Error body schema varies across providers even at matching HTTP statuses.

**Other providers' divergences** (<https://github.com/Oaklight/llm-rosetta/issues/185>): OpenRouter uses `message.reasoning` + `reasoning_details`; DeepSeek/Qwen/Moonshot/Volcengine use `message.reasoning_content` + `thinking` object; Groq a top-level `reasoning` field; Ollama injects a non-spec `reasoning` field that breaks strict OpenAI clients.

**Implication for fixmill:** treat thinking output as opt-in (force `thinking:{type:"disabled"}` or strip `<think>` tags); don't assume `reasoning_content` exists on MiniMax; compute per-audit cost from the returned `usage`, never from estimates.

## 3. Per-audit cost — MiniMax-M3 standard tier (≤512k)

| Scenario | In | Out | Cost |
|---|---|---|---|
| Small | 2,000 | 500 | $0.0012 |
| Typical | 5,000 | 750 | **$0.0024** |
| Large | 8,000 | 1,000 | $0.0036 |

Priority tier ≈ 1.5×. Monthly projection at typical size: 1k audits → $2.40, 10k → $24, 100k → $240. Sub-cent per audit.

## Spec-ready facts

| Field | Value |
|---|---|
| Endpoint | `POST {base_url}/chat/completions` |
| Default base URL | `https://api.minimax.io/v1` (China: `https://api.minimaxi.com/v1`) |
| Auth header | `Authorization: Bearer <MINIMAX_API_KEY>` |
| Recommended cheap model | `MiniMax-M3` (fallback `MiniMax-M2.7`) |
| Context window | M3: 1M; M2.x: 204,800 |
| Price (M3 ≤512k, std) | $0.30/M in · $1.20/M out · $0.06/M cache |
| Per-audit (5k/750 tokens) | **$0.0024** standard |
| OpenAI-compat caveats | thinking default on; `reasoning_split` non-standard; M3 prefers `max_completion_tokens`; `n=1` only; tokenizer ≠ OpenAI's |

**Unverifiable / verify in code:** exact clean `message.content` shape with `thinking:{type:"disabled"}` on M3; whether MiniMax-M2-her is exposed on the OpenAI-compat route; precise byte→token ratio for Sentry JSON payloads (use returned `usage`).
