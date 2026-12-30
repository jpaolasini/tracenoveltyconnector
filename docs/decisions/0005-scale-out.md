# 0005: Scaling beyond one replica

Status: open, needed before Beta

## Context and problem statement

Chains need all spans of a trace together. A vocabulary needs all traffic for a service
together. No single routing key gives both.

## Considered options

- Route by trace ID and share the vocabulary through an external store. Accurate; adds a
  dependency and network calls on state changes.
- Two tiers: the first, routed by trace ID, extracts patterns; the second, routed by
  service, keeps the vocabulary. No external store; needs a format for passing patterns.
- Route by trace ID and accept a partial vocabulary per replica. Simple, but the same
  pattern is reported by several replicas and rare patterns look rarer.
- One replica for detection. Simple, limited by one machine.

## Decision outcome

None yet. Alpha uses one replica. Its throughput measurement shows how urgent this is.
