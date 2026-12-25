# What people use it for

## Sharing spare tokens

You have API credit you won't use this month, and someone else has none. Donate a key with a token limit, and other people running TknGate can use it without seeing the key. See [token sharing](./token-sharing.md).

## Stopping a runaway agent

An agent gets stuck in a loop at 2 a.m. and sends thousands of requests. If its key has a $5 budget, it gets switched to a cheaper model at $3.50 and blocked at $4.75.

## Keeping your real key away from agents

If a web page or document tricks your agent into printing its API key, the attacker gets a virtual key with a small budget that you can cancel, not your real one.

## Using several keys as one

Donate a few of your own keys, and TknGate takes turns between them. If one is rate-limited, it tries the next.

## Sending less code

Coding tools often send whole files. Trimming removes comments and function bodies from long prompts, so you pay for fewer tokens. Turn it off if your agent needs to see the full code.
