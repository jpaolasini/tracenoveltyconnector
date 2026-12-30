# 0003: Report new behaviour when it becomes established

Status: accepted

## Context and problem statement

The simplest confidence model alerts only on patterns that fail to repeat, and accepts a
pattern seen 25 times in six hours silently. Both motivating scenarios can repeat: malware that calls home
on a schedule, or a deploy that bypasses the fraud check for everyone.

## Considered options

- Alert only on one-off patterns.
- Alert on every first sighting.
- Report both outcomes, one-off and recurring, once each and labelled differently.

## Decision outcome

Report both outcomes, each once and with its own label. The first sighting has a third
label, so the three events are never confused:

| Label        | Meaning                                  |
| ------------ | ---------------------------------------- |
| `first_seen` | Never seen before; outcome not yet known |
| `recurring`  | Repeated enough to be accepted as normal |
| `one_off`    | Did not repeat enough within its window  |

The person installing the connector tunes the thresholds, which labels are sent and their
severity. All three are on by default. A sensible starting point is to page on one-off
destinations and review recurring ones daily or after each deploy.

### Consequences

- Switching a label off hides its findings but does not change what is learned.
- Switching `recurring` off restores the blind spot described above, so it logs a warning
  at startup.
- Nothing is reported while a service is still being learned, so a first start is silent
  (LIF-10 to LIF-15).
- A release adding real behaviour produces `first_seen` and then one outcome per new
  pattern. DET-25 limits this to the shallowest new chain, and LIF-16 groups the rest.
- Frequency still separates the two cases, so the original insight is kept.
