# Token sharing

People running TknGate can share AI tokens with each other directly. There is no central server.

## Give tokens

Turn sharing on in `tkngate.yaml` first:

```yaml
p2p:
  enabled: true
```

Then donate a key and start:

```bash
tkngate pool donate --provider openai --limit 100000
tkngate serve
```

TknGate asks for the key, checks that it works, encrypts it and saves it on your machine. `--limit` is the total number of tokens people can use from it.

See what is left, or take a key back from the dashboard's **Mesh** tab:

```bash
tkngate pool status --provider openai
```

Your own requests to that provider use donated keys too, so they count towards the same limit.

## Use shared tokens

In `tkngate.yaml`, leave the provider's key empty and turn sharing on:

```yaml
providers:
  openai:
    api_key: ""

p2p:
  enabled: true
```

TknGate only asks other people when you have no key of your own for that provider. Shared tokens work for chat requests, not embeddings or audio.

## How nodes find each other

- **On the same network:** automatically.
- **Over the internet:** through the public libp2p network.
- **Directly:** add someone's address to `p2p.bootstrap_peers`.

`tkngate peers list` shows who you are connected to. TknGate picks the node that answers fastest and tries the next one if it fails.

## What each side can see

| | Donated key | Prompt and reply |
|---|---|---|
| Person borrowing | No | Yes |
| Person sharing | Yes | Yes |
| AI provider | Yes | Yes |
| Anyone in between | No | No |

Prompts are encrypted on the way, but the node that serves a request has to open it to call the provider. Don't send private data through shared tokens.

## Limits that protect donors

- **Total limit:** once the donated tokens are used up, the key stops being shared. Prompts and replies both count. The limit is checked before each request, so the last reply can go slightly over.
- **Per person:** each borrower gets about 10,000 tokens (`mesh.free_rider_limit`). The count starts again when you restart TknGate.
- **Your rules:** prompts from other people go through your own blocklist when `waf.enabled` is on.
- **Trust score:** with `mesh.reputation_enabled: true`, nodes that send blocked prompts lose trust and are cut off if they keep going.

There is no private group option yet. Anyone running TknGate who can reach your node can use what you donate.

Keep `mesh.strict_zkp_mode` off if you want to share. It is an experiment, and nodes can't check each other's proofs yet.

Some providers don't allow sharing API access. Check their terms before you donate a key.
