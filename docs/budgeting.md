# Budgets

TknGate adds up what each request costs and blocks agents that spend too much.

| Zone | When | What happens |
|---|---|---|
| Green | Under 70% of the budget | Requests go through |
| Amber | 70% or more | The key is switched to `fallback_model` |
| Red | 95% or more | New requests are blocked with `429` |

These zones apply to each virtual key. Your total budget (`global_limit_usd`) only warns in amber, and blocks everyone in red.

```yaml
budget:
  global_limit_usd: 50.00       # everything added together
  max_session_cost_usd: 5.00    # each session, when keys are not required
  fallback_model: "gpt-4o-mini"
  amber_threshold_pct: 70
  red_threshold_pct: 95
```

Set `fallback_model` to a model your provider offers. The default only works with OpenAI.

## Good to know

- Budgets don't reset by themselves yet. `tkngate budget reset` clears the total and all sessions. Virtual keys keep their own totals, so make a new key when one runs out.
- Budgets stop the next request. A streamed reply that has already started is allowed to finish.
- Costs are estimates from a built-in price list, so they won't match your bill exactly.

## Alerts

TknGate can send a Slack message, webhook or email when a budget turns amber or red. Set this up under `alerts` in `tkngate.yaml`.
