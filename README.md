# OctoCopy

A hybrid **Go + Python** terminal app with a **orange-accented UI** and an **octopus mascot** that generates social media captions, ad headlines, and CTAs via any LLM on OpenRouter.

## About

**What it does**  
Enter a product and target audience, get back three pieces of ready-to-use marketing copy — with a friendly orange octopus cheering you on.

| Asset | Constraints |
|-------|-------------|
| **Social Media Caption** | 1–3 sentences, conversational, platform-agnostic |
| **Ad Headline** | Under 10 words, benefit-driven, punchy |
| **Call to Action** | 4–6 words, action-oriented, urgent but natural |

**The Octopus 🐙**  
The octopus is your companion through the app — it's neutral on the form, thinking while the API runs, happy when results arrive, and sad if something goes wrong. Rendered in orange `#FF7A00`.

**Save to disk**  
Press `s` on the results screen and a JSON file is written straight to **`Marketing Details/`** in your current working directory, named after the product.

## How it works

```mermaid
flowchart TD
    S([Launch]) --> C{Config exists?}
    C -- No --> K["Key Input<br/>🐙neutral"]
    K --> F
    C -- Yes --> F

    F["Form<br/>🐙neutral"] --> E{User presses Enter?}
    E -- No --> F
    E -- Yes --> L

    L["Loading<br/>🐙thinking"] --> G
    G{Go spawns python} --> PY

    PY[generate.py] --> OA[OpenRouter POST]
    OA --> J[JSON]
    J --> G

    G --> V{Valid?}
    V -- No --> ERR["Error<br/>🐙sad"]
    V -- Yes --> R["Results<br/>🐙happy"]

    R --> N{Action}
    N -- Enter --> F
    N -- s --> SAVE["Save to<br/>Marketing Details/"]
    N -- q --> Q([Quit])
    SAVE --> R
    ERR --> N
```

### Pet expressions

| State | Eyes | Emotion |
|-------|------|---------|
| **Excited** (key input) | `O O` | First-time setup, big wide eyes |
| **Neutral** (form) | `@ @` | Calm, ready for input |
| **Curious** (loading) | `• ?` | One eyebrow raised, thinking |
| **Joyful** (results) | `^ ^` | Happy with the output |
| **Tearful** (error) | `; ;` | Sad something went wrong |

```
    ,---.
   ( @ @ )   ← eyes change per state
    ).-.(
   '/|||\`
     '|`
```

## Screens

### Form (key input / main input)
```
  ◆  OctoCopy
  ────────────────────────────────────────

    ,---.
   ( @ @ )
    ).-.(
   '/|||\`
     '|`

  Product Name
  ┌──────────────────────────────────────┐
  │ Noise-cancelling headphones          │
  └──────────────────────────────────────┘

  Target Audience
  ┌──────────────────────────────────────┐
  │ remote workers who coffee-shop       │
  └──────────────────────────────────────┘

  enter  generate  ·  tab  switch  ·  ctrl+c  quit
```

### Loading
```
  ◌    ,---.
      ( @ ? )
       ).-.(
      '/|||\`
        '|`

  Generating marketing copy...
```

### Results
```
    ,---.
   ( ^ ^ )
    ).-.(
   '/|||\`
     '|`

  Product     Noise-cancelling headphones
  Audience    remote workers

  Social Media Caption
  ┌──────────────────────────────────────┐
  │ Your corner office is wherever you   │
  │ open your laptop — even at the       │
  │ busiest café. Block the chaos.       │
  └──────────────────────────────────────┘

  Ad Headline
  ┌──────────────────────────────────────┐
  │ Focus Anywhere, Anytime              │
  └──────────────────────────────────────┘

  Call to Action
  ┌──────────────────────────────────────┐
  │ Shop Now & Tune Out the Noise        │
  └──────────────────────────────────────┘

  ✔  Saved to Marketing Details/noise-cancelling-headphones.json

  enter  new  ·  s  save  ·  q  quit
```

## How to run

```bash
# One time
go mod tidy

# Build
go build -o octocopy.exe

# Run
./octocopy.exe
```

**First launch** — enter your OpenRouter API key (saved permanently).  
**Subsequent launches** — straight to the form.

### Requirements

| Tool | Version |
|------|---------|
| [Go](https://go.dev) | 1.21+ |
| [Python](https://python.org) | 3.10+ (stdlib only) |
| [OpenRouter API key](https://openrouter.ai/keys) | free account |

## Saved results

Press `s` to save. Files land in:

```
./Marketing Details/<product-name>.json
```

Example `noise-cancelling-headphones.json`:

```json
{
  "product": "Noise-cancelling headphones",
  "target_audience": "remote workers who coffee-shop",
  "social_media_caption": "...",
  "ad_headline": "Focus Anywhere, Anytime",
  "cta": "Shop Now & Tune Out the Noise",
  "saved_at": "2026-05-20T14:30:00Z"
}
```

## Project structure

```
├── main.go              Go TUI (Bubble Tea + octopus mascot)
├── generate.py          Python script (OpenRouter caller)
├── go.mod / go.sum      Go dependencies
├── Marketing Details/   Saved results (created on first save)
└── README.md
```

## Prompt design

The system prompt in `generate.py` uses:

- **Role priming** — casts the model as a professional marketing copywriter.
- **Inline constraints** — length, style, and format rules per output field.
- **Hard JSON constraint** — demands raw JSON with no markdown; Python strips fences as fallback.
- **Minimal input** — just `"Product: ...\nTarget audience: ..."` to avoid anchoring.
- **Temperature 0.7** — balances creativity with coherence.
