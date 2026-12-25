<p align="center">
  <img src="./public/tkngate-logo.jpg" alt="TknGate logo" width="120">
</p>

<h1 align="center">TknGate</h1>
<p align="center"><strong>Share AI tokens with other people. Block agents that go too far.</strong></p>
<p align="center">
  <a href="#share-tokens">Share tokens</a> •
  <a href="#block-requests">Block requests</a> •
  <a href="#quick-start">Quick start</a> •
  <a href="./docs">Docs</a> •
  <a href="https://tkngate.com">Website</a>
</p>

TknGate is a small program that sits between your AI agents and providers like OpenAI, Anthropic and DeepSeek. Your agents talk to TknGate, and TknGate talks to the provider.

That gives you two things:

- **Sharing.** Donate spare tokens from your API key, and other people running TknGate can use them without ever seeing the key.
- **Blocking.** Give each agent its own key with a dollar limit. When it reaches the limit, sends too many requests or trips one of your rules, TknGate stops it.

It is one Go program that runs on your own machine, and it is free and open source.

## Share tokens

**To give tokens,** set `p2p.enabled: true` in `tkngate.yaml`, then donate a key and choose how many tokens people can use:

```bash
./tkngate pool donate --provider openai --limit 100000
./tkngate serve
```

**To use shared tokens,** leave that provider's `api_key` empty in `tkngate.yaml` and set `p2p.enabled: true`. When you have no key of your own, TknGate finds someone who is sharing and sends the request through them.

```bash
./tkngate peers list   # who you are connected to
```

What happens to a shared request:

1. Your TknGate encrypts the prompt for one other node and sends it there.
2. That node checks it against its own blocking rules.
3. It calls the provider with the donated key and sends the reply back, encrypted.

The donated key never leaves the donor's machine, and both the prompt and the reply count towards the donor's limit.

**Know this before you share or borrow:**

- The person whose key you use can read your prompt, and so can the provider. Don't send anything private through shared tokens.
- Anyone running TknGate who can reach your node can use what you donate. There is no private group option yet.
- The limit is checked before each request, so the last reply can go slightly over it.
- Some providers don't allow sharing API access. Check their terms first.

More detail: [docs/token-sharing.md](./docs/token-sharing.md)

## Block requests

Every agent needs a virtual key. It works like a normal API key, but you control it:

```bash
./tkngate auth generate --name "my-agent" --limit 10
./tkngate auth revoke --name "my-agent"
```

TknGate blocks a request when:

| Reason | What you set |
|---|---|
| It has no valid key | Always on |
| The key has used up its budget | `--limit` on the key |
| Total spending is over your limit | `budget.global_limit_usd` |
| It is sending too fast | `rate_limit` |
| The key isn't allowed to use that provider | `--providers` on the key |
| The prompt matches a known jailbreak phrase or your own rule | `waf.blocklist` |

Budgets stop the next request. A streamed reply that has already started is allowed to finish.

TknGate also replaces emails, phone numbers, card numbers, API keys and other secrets in prompts before they are sent.

## Quick start

**1. Download it** for your computer from the [latest release](https://github.com/tkngate/tkngate/releases/latest) and unpack it:

| Computer | File |
|---|---|
| Windows | `tkngate-windows-x64.zip` |
| Mac (M1 or newer) | `tkngate-macos-arm64.tar.gz` |
| Mac (Intel) | `tkngate-macos-x64.tar.gz` |
| Linux | `tkngate-linux-x64.tar.gz` or `tkngate-linux-arm64.tar.gz` |

The files aren't signed yet, so your computer may warn you the first time:

- **Windows:** click **More info**, then **Run anyway**.
- **Mac:** run `xattr -d com.apple.quarantine tkngate` in the folder.

**2. Start it.** Open a terminal in that folder. On Windows, type `.\tkngate` instead of `./tkngate`.

```bash
./tkngate serve
```

The first start makes a master key, which you use to sign in, and a settings file called `tkngate.yaml`.

**3. Add a provider key.** Open `http://localhost:7478`, sign in with the master key and paste your key under **Providers**.

**4. Make a key for your agent** in a second terminal in the same folder:

```bash
./tkngate auth generate --name "my-agent" --limit 10
```

Now point your agent at TknGate and use the virtual key you just made:

```python
from openai import OpenAI

client = OpenAI(
    base_url="http://localhost:7477/openai/v1",
    api_key="tkngate-sk-...",
)
```

For another provider, change `openai` in the URL to `anthropic`, `deepseek`, `mistral`, `kimi`, `groq`, `ollama` or `gemini`. There are also small helper libraries for Node.js, Python, Go, Java, Ruby, C#, Rust and PHP: see [docs/sdk.md](./docs/sdk.md).

To look around with made-up data first, run `./tkngate serve --demo` and open `http://localhost:8478`.

## Also included

- **Cache:** repeated questions are answered from memory instead of being paid for twice.
- **Failover:** if a provider is down, chat requests can go to another one you have a key for.
- **Shadow mode:** copy some requests to a second model to compare answers.
- **Code trimming:** cut comments and function bodies out of long prompts to save tokens.
- **Prometheus metrics** at `http://localhost:7478/metrics`.

## Build it yourself

You need [Go 1.26](https://go.dev/dl/) or newer.

```bash
git clone https://github.com/tkngate/tkngate.git
cd tkngate
go build -o tkngate
```

## Run it with Docker or Kubernetes

```bash
docker compose up -d
```

```bash
helm install tkngate ./charts/tkngate \
  --set config.providers.openai.api_key="sk-proj-YOUR_KEY" \
  --set config.budget.global_limit_usd=50
```

## Docs

- [How it works](./docs/how-it-works.md)
- [Token sharing](./docs/token-sharing.md)
- [Virtual keys](./docs/virtual-keys.md)
- [Budgets](./docs/budgeting.md)
- [Rate limits](./docs/rate-limiting.md)
- [How keys are stored](./docs/key-storage.md)
- [Shadow mode](./docs/shadow-mode.md)
- [Command list](./docs/cli-reference.md)

## Contributing

Bug reports and pull requests are welcome. See [CONTRIBUTING.md](./CONTRIBUTING.md). To report a security problem, see [SECURITY.md](./SECURITY.md).

Licensed under [Apache 2.0](./LICENSE).
