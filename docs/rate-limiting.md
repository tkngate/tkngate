# Rate limits

A stuck agent can send hundreds of requests a minute. Rate limits stop it before it drains your budget or gets your key banned.

```yaml
rate_limit:
  enabled: true
  requests_per_minute: 60
  burst_size: 10
```

- `requests_per_minute`: how fast each key can go over time.
- `burst_size`: how many requests it can send at once before the limit applies.

Each virtual key is counted separately. Requests over the limit get `429 Too Many Requests`.
