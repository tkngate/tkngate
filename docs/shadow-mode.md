# Shadow mode

Shadow mode lets you try another model on your real requests. Your agent keeps getting answers from its normal model, while a copy of some requests goes to a second one so you can compare.

```yaml
shadow:
  enabled: true
  target_provider: "deepseek"
  target_model: "deepseek-chat"
  traffic_fraction: 0.1   # copy 10% of requests
```

The provider you test also needs an `api_key` and a `base_url` under `providers`. Answers appear in the dashboard's **Shadow** tab.

- It only copies chat requests.
- It never slows down the real answer.
- The copies cost money, and TknGate doesn't count them in your budget.
