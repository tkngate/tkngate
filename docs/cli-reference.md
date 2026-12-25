# Commands

Run `tkngate` on its own for a menu, or use these commands directly.

## Run

| Command | What it does |
|---|---|
| `tkngate serve` | Start TknGate and the dashboard |
| `tkngate serve --demo` | Start with made-up data, to look around |
| `tkngate monitor` | Watch live traffic in the terminal |
| `tkngate generate-master-key` | Create a master key and save it to `.env` |
| `tkngate config validate` | Check `tkngate.yaml` for mistakes |
| `tkngate config show` | Show the settings in use |
| `tkngate providers test` | Check that your provider keys work |

## Share tokens

| Command | What it does |
|---|---|
| `tkngate pool donate --provider openai --limit 100000` | Share a key, with a total token limit |
| `tkngate pool status --provider openai` | See donated keys and what is left |
| `tkngate peers list` | See who you are connected to |

`pool donate` asks for the key without showing it. You can pass `--key` in scripts, but it may stay in your shell history.

## Block and limit

| Command | What it does |
|---|---|
| `tkngate auth generate --name "my-agent" --limit 10` | Create a virtual key with a $10 budget |
| `tkngate auth list` | List keys and what they have spent |
| `tkngate auth revoke --name "my-agent"` | Cancel a key |
| `tkngate org create --name "my-team" --limit 100` | Create a group of keys with a shared budget |
| `tkngate budget status` | Show spending |
| `tkngate budget reset` | Clear the total and all sessions |
| `tkngate waf status` | Show whether prompt blocking is on |
| `tkngate waf rules` | List the blocking rules |

## Cache

| Command | What it does |
|---|---|
| `tkngate cache status` | Show cache use |
| `tkngate cache clear` | Empty the cache |

## Experimental

`tkngate waf prove` and `tkngate waf verify` create and check a zero-knowledge proof for a prompt. They don't protect anything yet, so don't rely on them.
