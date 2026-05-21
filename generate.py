#!/usr/bin/env python3
import json
import os
import sys
import urllib.error
import urllib.request


SYSTEM_PROMPT = """You are a professional marketing copywriter specializing in digital advertising and social media content.

Given a product name and a target audience, generate three marketing assets:

1. A **social media caption** (1-3 sentences, attention-grabbing, platform-agnostic, conversational tone)
2. An **ad headline** (under 10 words, benefit-driven, punchy)
3. A **call-to-action (CTA)** (4-6 words, action-oriented, urgent but natural)

Return ONLY valid JSON with no markdown wrapping, no explanation, no commentary. Use this exact schema:

{
  "product": "<product name>",
  "target_audience": "<audience>",
  "social_media_caption": "...",
  "ad_headline": "...",
  "cta": "..."
}"""


def main() -> None:
    api_key = os.environ.get("OPENROUTER_API_KEY")
    if not api_key:
        print(json.dumps({"error": "OPENROUTER_API_KEY not set"}))
        sys.exit(1)

    if len(sys.argv) < 3:
        print(json.dumps({"error": "Usage: generate.py <product> <audience>"}))
        sys.exit(1)

    product = sys.argv[1]
    audience = sys.argv[2]

    payload = {
        "model": "openai/gpt-4o-mini",
        "messages": [
            {"role": "system", "content": SYSTEM_PROMPT},
            {
                "role": "user",
                "content": f"Product: {product}\nTarget audience: {audience}",
            },
        ],
        "temperature": 0.7,
        "max_tokens": 500,
    }

    req = urllib.request.Request(
        "https://openrouter.ai/api/v1/chat/completions",
        data=json.dumps(payload).encode("utf-8"),
        headers={
            "Authorization": f"Bearer {api_key}",
            "Content-Type": "application/json",
            "HTTP-Referer": "https://github.com/user/octocopy",
            "X-Title": "OctoCopy",
        },
        method="POST",
    )

    try:
        with urllib.request.urlopen(req, timeout=60) as resp:
            result = json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        body = e.read().decode("utf-8", errors="replace")
        print(json.dumps({"error": f"OpenRouter API error {e.code}: {body}"}))
        sys.exit(1)
    except Exception as e:
        print(json.dumps({"error": str(e)}))
        sys.exit(1)

    try:
        content = result["choices"][0]["message"]["content"].strip()
    except (KeyError, IndexError) as e:
        print(
            json.dumps(
                {"error": f"Unexpected API response structure: {e}", "raw": str(result)}
            )
        )
        sys.exit(1)

    if content.startswith("```"):
        content = content.split("\n", 1)[-1]
        content = content.rsplit("```", 1)[0].strip()

    try:
        parsed = json.loads(content)
    except json.JSONDecodeError as e:
        print(
            json.dumps(
                {"error": f"Model output was not valid JSON: {e}", "raw": content}
            )
        )
        sys.exit(1)

    print(json.dumps(parsed, indent=2, ensure_ascii=False))


if __name__ == "__main__":
    main()
