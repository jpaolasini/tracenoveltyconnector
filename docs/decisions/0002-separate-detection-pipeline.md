# 0002: Run detection in a separate pipeline

Status: accepted

## Context and problem statement

Chains need whole traces, so spans must be buffered. In the export pipeline that buffer
would delay the user's traces and could drop them.

## Considered options

- One pipeline, with the connector beside the normal exporter.
- Two trace pipelines fed by the same receiver.

## Decision outcome

Two pipelines. Only the detection pipeline buffers.

### Consequences

- The receiver still calls both pipelines in the same request and combines their errors, so
  OPS-1 and OPS-2 remain necessary.
- `memory_limiter` is left out of the detection pipeline: its refusal would reach the
  receiver and could cause already exported data to be resent. The memory used by
  `groupbytrace` must be bounded with `num_traces` instead.
- Buffered traces cost extra memory.
- Isolation is not complete in Beta. At v0.167.0 `groupbytrace` queues 10,000 events and
  then blocks its caller instead of returning an error or dropping. Under sustained
  overload that would hold up the shared receiver, and with it the client's request. OPS-2
  makes this less likely by keeping the step after it fast. OQ-14 decides whether to
  remove the risk. Alpha does not use `groupbytrace`.
