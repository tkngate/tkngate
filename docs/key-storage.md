# How keys are stored

## Donated keys

Keys you add with `tkngate pool donate` are encrypted with AES-256-GCM before they are saved in `~/.tkngate/budget.db`. They are only decrypted in memory, at the moment a request needs them. Someone who copies that file can't read the keys without your master key.

## The master key

`TKNGATE_MASTER_KEY` is a 32-character key that does two jobs: it encrypts donated keys, and it signs you in to the dashboard.

```bash
tkngate generate-master-key
```

This saves it to `.env` in the current folder. You can set it as an environment variable instead.

- Keep `.env` out of git. The project's `.gitignore` already does this.
- Don't store `.env` next to a copy of `budget.db`. Together they unlock your donated keys.
- If you lose the master key, donated keys can't be recovered and need to be added again.

## Provider keys

Keys you put in `tkngate.yaml` are stored as plain text, so protect that file. Agents never receive them. They only get a virtual key.

## Virtual keys

Only a hash of each virtual key is saved. The key itself is shown once, when you create it.
