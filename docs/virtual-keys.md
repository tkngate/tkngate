# Virtual keys

A virtual key is what you give an agent instead of your real API key. It starts with `tkngate-sk-`, has its own budget, and you can cancel it at any time.

## Create one

```bash
tkngate auth generate --name "my-agent" --limit 10
```

`--limit` is the budget in US dollars. The key is shown once, so copy it.

To allow only some providers:

```bash
tkngate auth generate --name "my-agent" --limit 10 --providers "openai,anthropic"
```

## Use it

Send it the way your SDK already sends API keys: `Authorization: Bearer` (OpenAI-style), `x-api-key` (Anthropic) or `x-goog-api-key` (Google).

## List and cancel keys

```bash
tkngate auth list
tkngate auth revoke --name "my-agent"
```

## What a blocked agent sees

| Status | Meaning |
|---|---|
| `401` | No key, or the key isn't valid |
| `403` | The key isn't allowed to use that provider |
| `429` | The budget is used up, or it is sending too fast |

## Allow requests without a key

On a machine only you use, you can turn the check off:

```yaml
server:
  allow_anonymous: true
```

Anyone who can reach the proxy can then spend your money.
