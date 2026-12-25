# How it works

Your agents send their AI requests to TknGate instead of straight to the provider. Each request goes through these steps:

1. **Check the key.** The request needs a valid virtual key, or it is refused.
2. **Check the budget.** If the key, its organization or your total budget is used up, the request is blocked. When a key gets close to its limit, TknGate switches it to a cheaper model (`budget.fallback_model`).
3. **Check the speed.** Keys that send too many requests per minute are blocked.
4. **Check the prompt.** Jailbreak phrases and your own blocklist rules are blocked. Emails, card numbers, API keys and other secrets are replaced.
5. **Trim it.** If trimming is on, long prompts have comments and function bodies removed from code.
6. **Look in the cache.** If the same question was answered recently, the saved answer is returned.
7. **Pick a key.** TknGate uses a donated key if you have one, then your own key. If you have neither, it asks another node that is [sharing tokens](./token-sharing.md).
8. **Send it and record the cost.** The reply goes back to your agent, and its cost is added to the key's total.

Costs are estimates based on a built-in price list. Check your provider's bill for exact amounts.
