# Trace Novelty Connector Specification

|                    |                                                      |
| ------------------ | ---------------------------------------------------- |
| Component          | `tracenoveltyconnector`, config type `trace_novelty` |
| Status             | Draft. Detection is not implemented.                 |
| Date               | 2026-12-30                                           |
| Collector baseline | v0.167.0                                             |

Related documents: [prior art](prior-art.md), [decisions](decisions/).

## 1. About this document

The key words MUST, MUST NOT, SHOULD, SHOULD NOT and MAY are to be interpreted as
described in BCP 14 ([RFC 2119](https://www.rfc-editor.org/rfc/rfc2119),
[RFC 8174](https://www.rfc-editor.org/rfc/rfc8174)) when, and only when, they appear in
capitals. Each requirement has a stable ID so that tests and commits can cite it. IDs
are never reused.

| Standard                                                                                                                      | Used for                                                                 |
| ----------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| BCP 14                                                                                                                        | Requirement wording                                                      |
| [OTEP template](https://github.com/open-telemetry/opentelemetry-specification/blob/main/oteps/0000-template.md)               | Coverage: motivation, behaviour, error modes, trade-offs, open questions |
| [Collector coding guidelines](https://github.com/open-telemetry/opentelemetry-collector/blob/main/docs/coding-guidelines.md)  | Naming and API conventions                                               |
| [Collector stability levels](https://github.com/open-telemetry/opentelemetry-collector/blob/main/docs/component-stability.md) | Meaning of Development, Alpha, Beta and Stable                           |
| [OpenTelemetry semantic conventions](https://opentelemetry.io/docs/specs/semconv/)                                            | Attribute and metric names                                               |
| [MADR](https://adr.github.io/madr/)                                                                                           | Decision records                                                         |

Values marked **(provisional)** are starting points to be confirmed by measurement.

## 2. Problem

Tracing shows where a request went once someone looks. It does not tell anyone that a
request went somewhere new, or failed to go somewhere it always goes. Latency, error and
throughput alerts miss this because every span can succeed while the path is wrong.

Two scenarios drive the design:

- **S1, skipped step.** A payment completes with every span healthy, but the fraud check
  was never called.
- **S2, new destination.** A service starts calling a host it has never contacted. This
  is either a new integration or a supply-chain compromise.

### 2.1 Goals

- Learn the structural vocabulary of an estate's traces without hand-written rules.
- Report when a trace falls outside that vocabulary, with enough context to act.
- Run as an ordinary, vendor-neutral Collector component with no special privileges.

### 2.2 Non-goals

- Blocking traffic, making sampling decisions or modifying spans.
- Latency, error-rate or throughput anomalies.
- A user interface. Findings go to the user's existing backend.
- Replacing network-level security tooling. Uninstrumented code and code that
  deliberately avoids instrumentation are invisible to tracing.

## 3. Terms

| Term         | Meaning                                                                  |
| ------------ | ------------------------------------------------------------------------ |
| Identity     | The service a pattern belongs to: environment, namespace, name, version  |
| Pattern      | Something learned: a destination, chain, inbound caller or expected call |
| Chain        | The ordered operations from the trace root to a span, inclusive          |
| Virtual node | An uninstrumented peer inferred from a span, as in `service_graph`       |
| Destination  | The resolved peer of an outbound span with no matching server span       |
| Vocabulary   | All patterns recorded for an identity                                    |
| Candidate    | A pattern seen, but not yet often enough to be accepted                  |
| Promoted     | A pattern accepted as normal                                             |
| Anomaly      | A pattern that did not recur enough within its window                    |
| Finding      | A report about a pattern, sent to the user                               |

## 4. Detection

| ID  | Detects                                             | Phase                                                |
| --- | --------------------------------------------------- | ---------------------------------------------------- |
| D1  | New outbound destination                            | Alpha                                                |
| D2  | New chain                                           | Beta                                                 |
| D3  | Missing expected call                               | Beta                                                 |
| D4  | Calls in an unexpected order                        | Backlog                                              |
| D5  | Abnormal repetition, such as a retry storm          | Backlog                                              |
| D6  | Known operation reached from a new caller           | Covered by D2, since the caller is part of the chain |
| D7  | Truncated trace                                     | Beta, as a guard for D2 and D3                       |
| D8  | Rare but known fallback path                        | Backlog                                              |
| D9  | Same chain, changed attributes such as `http.route` | Backlog                                              |
| D10 | New inbound caller with no client span              | Backlog, low cost once D1 exists                     |

### 4.1 Identity

- **DET-1** The identity MUST be `(deployment.environment.name, service.namespace,
  service.name, service.version)`, read from resource attributes.
- **DET-2** The deprecated `deployment.environment` MUST be used when
  `deployment.environment.name` is absent.
- **DET-3** `service.version` MUST be treated as an opaque string, never ordered.
- **DET-4** `service.instance.id` MUST NOT be part of the identity. The approximate number
  of distinct instances per pattern SHOULD be recorded: one instance behaving differently
  from its siblings is a stronger signal than all of them changing.
- **DET-5** A missing `service.name`, or one beginning `unknown_service`, MUST raise a
  configuration warning, because unrelated services would share a vocabulary.
- **DET-6** A missing service or span name MUST be replaced by a fixed stand-in, never
  cause the span to be dropped. Otherwise leaving the name out would hide a call.

### 4.2 D1: new outbound destination

An outbound span is a `CLIENT` or `PRODUCER` span. It has a virtual node when no matching
`SERVER` or `CONSUMER` span arrives within the pairing window.

- **DET-10** D1 MUST be keyed by `(identity, destination)` in Alpha. Keying by chain as
  well needs whole traces and arrives with D2. `api.stripe.com` is normal from checkout
  and suspicious from a health check, so the chain key remains the target.
- **DET-11** Destination attributes MUST be read in configured order, first non-empty
  value wins. The default order is `server.address`, `net.peer.name`, host of `url.full`,
  host of `http.url`, `network.peer.address`, `net.sock.peer.addr`,
  `peer.service.name`, `peer.service`, `messaging.system`, `rpc.service`,
  `db.namespace`, `db.name`, `db.system.name`, `db.system`.
- **DET-12** URLs MUST be reduced to their host before storage or output.
- **DET-13** Hosts MUST be lower-cased and stripped of a trailing dot.
- **DET-14** Users MUST be able to declare internal suffixes, an allowlist, a denylist and
  grouping rules for generated hosts and IP ranges. A denylist match MUST be reported on
  first sight, including during the learning period.
- **DET-15** An unpaired span with no destination attribute MUST be counted, not guessed.

DET-11 differs deliberately from `service_graph`, which prefers logical names. A logical
name such as `peer.service` can stay the same while the host behind it changes, which is
exactly what S2 needs to catch. Grouping rules trade detail for noise: grouping all of
`*.s3.amazonaws.com` also hides an attacker's bucket.

An unpaired span does not prove the peer is external. The server span may be late, sampled
out, or sent to another Collector (section 8).

### 4.3 D2: new chain

- **DET-20** A chain element MUST be `(service.namespace, service.name, span name)`.
- **DET-21** The encoding MUST be unambiguous (length-prefixed) and versioned, so a change
  of encoding cannot be mistaken for new behaviour.
- **DET-22** A hash collision MUST NOT silently accept a new chain. Use a hash of at least
  128 bits, or compare the full chain on a match.
- **DET-23** Consecutive repeats of an element MUST collapse to one, and chain depth MUST
  be capped (64, provisional), so recursion cannot create unlimited chains. At the
  cap the oldest elements after the root are dropped, and the chain is marked as pruned.
- **DET-27** The root and the last element MUST always be part of a chain's identity.
  Padding a path with extra calls must not hide where it started or where it ended.
- **DET-24** Sibling order MUST NOT affect the hash, because concurrency makes it unstable.
- **DET-25** When a new element makes all its descendants new, only the shallowest new
  chain MUST be reported, with a count of affected descendants.
- **DET-26** Span links SHOULD NOT extend a chain. A trace joined only by links is separate.

Span names must be low-cardinality, for example `GET /orders/{id}`. The connector SHOULD
warn when an identity's span names look unbounded.

### 4.4 D3: missing expected call

A step that is skipped takes its whole subtree with it. The surviving spans keep their
usual chains, so **D2 sees nothing wrong**. D3 is therefore the only detector for S1, for
leaf and non-leaf calls alike. Published results can suggest
otherwise because they delete a span and reattach its children, which a real skip does
not do.

- **DET-30** For each parent chain, the connector MUST track how often each direct child
  operation occurs.
- **DET-31** An absent child MUST be reported when its historical frequency is at least
  `min_frequency` (0.999, provisional) over at least `min_observations` (1000,
  provisional) parent observations.
- **DET-32** Parents that ended in error MUST be excluded, since failing early is a normal
  reason to skip later calls.
- **DET-33** Traces suspected to be truncated MUST be excluded.
- **DET-34** An expected child that disappears after a version change MUST be reported as a
  removed call, distinct from an intermittent omission.

Optional branches, caches and feature flags lower a child's frequency below the threshold
and are not reported. That is a known limit: D3 only covers near-invariant steps.

### 4.5 D7: truncated traces

- **DET-40** A trace in which any span cannot be reached from a root MUST be marked as
  suspected truncated. This covers a missing root, a missing parent and a parent loop.
- **DET-41** Suspected truncated traces MUST NOT update the vocabulary or produce D2 or D3
  findings. They MUST be counted.
- **DET-42** A span ID that occurs more than once in a trace MUST be counted once, because
  clients may resend.

## 5. Confidence model

Frequency is the signal. A pattern that repeats is behaviour; one that occurs once and
never again is suspicious. Repetition alone does not make new behaviour safe, though: a
compromised service that calls its control server every minute repeats, and so does a bug
that sends every payment around the fraud check. New behaviour that becomes established is
therefore reported once as well
([decision 0003](decisions/0003-report-recurring-novelty.md)).

```
first sighting ──▶ CANDIDATE ──▶ PROMOTED   threshold reached: finding "recurring"
                       │             ▲
                       │             │ threshold reached later
                       ▼             │
                    ANOMALY ─────────┘      window expired: finding "one_off"
```

- **LIF-1** The first sighting of a pattern MUST create a Candidate and emit one
  `first_seen` finding. Later windows for the same pattern MUST NOT repeat it.
- **LIF-2** A Candidate reaching `promote_threshold` within `candidate_ttl` MUST become
  Promoted and emit one `recurring` finding.
- **LIF-3** A Candidate whose window expires below the threshold MUST become an Anomaly and
  emit one `one_off` finding.
- **LIF-4** An Anomaly MUST NOT age into acceptance. A later sighting opens a new window,
  and each window ends in at most one `recurring` or `one_off` finding.
- **LIF-5** Promoted patterns MUST be silent.
- **LIF-6** Time the connector was not running MUST NOT count towards `candidate_ttl`.
- **LIF-7** Repeated occurrences within one trace MUST count once.
- **LIF-8** Users MUST be able to accept or reject a pattern explicitly. Alpha does this
  through the allowlist and denylist.

`one_off` arrives after `candidate_ttl` by design. Anyone needing an immediate signal can
alert on `first_seen` for selected services and accept the noise.

### 5.1 Presets

| `trust_level` | `promote_threshold` | `candidate_ttl` | Behaviour                                                                                                         |
| ------------- | ------------------- | --------------- | ----------------------------------------------------------------------------------------------------------------- |
| 0             | never promotes      | 1h              | Alert on `first_seen`. Nothing is accepted, so every active window also ends in `one_off`. Every deploy is noisy. |
| 1             | 5                   | 1h              | Strict                                                                                                            |
| 2 (default)   | 25                  | 6h              | Balanced                                                                                                          |
| 3             | 100                 | 24h             | Permissive                                                                                                        |

All values are provisional. Setting a threshold or window explicitly overrides the preset.
A legitimate monthly job is reported monthly until allowlisted.

### 5.2 Tuning

```yaml
connectors:
  trace_novelty:
    trust_level: 2
    destination:             # optional, overrides the preset for one pattern kind
      promote_threshold: 50
      candidate_ttl: 12h
    findings:                # defaults shown
      first_seen: { enabled: true, severity: info }
      recurring:  { enabled: true, severity: warn }
      one_off:    { enabled: true, severity: warn }
      removed:    { enabled: true, severity: warn }
      denied:     { severity: error }
```

- **LIF-30** Users MUST be able to set `promote_threshold` and `candidate_ttl` globally and
  per pattern kind. The most specific setting wins.
- **LIF-31** Users MUST be able to switch each finding outcome on or off and set its log
  severity. `denied` MUST NOT be switched off; removing the denylist entry does that.
- **LIF-32** Switching an outcome off MUST NOT change learning or state.
- **LIF-33** Switching `recurring` off MUST log a warning at startup, because behaviour that
  repeats would then be accepted without a `recurring` finding.

### 5.3 Learning period

To a new vocabulary everything is new, so reporting from the start would be a storm. Each
service is therefore learned in silence first.

```yaml
connectors:
  trace_novelty:
    learning:                  # defaults shown, all provisional
      min_duration: 24h        # covers a daily cycle
      min_traces: 1000
      settled_after: 500       # consecutive traces with nothing new
      max_duration: 168h
    max_findings_per_hour: 20  # per service, then grouped
```

- **LIF-10** A new `(environment, namespace, name)` MUST enter a learning period. No
  finding is emitted during it, including `first_seen`, except denylist matches.
- **LIF-11** Learning MUST end only when `min_duration` has passed, `min_traces` have been
  seen, and the last `settled_after` traces contained no new pattern.
- **LIF-13** If that has not happened by `max_duration`, the service MUST stay silent and be
  reported as unable to settle, with the condition that was not met. Usual causes are very
  low traffic and unbounded span names. The user can then adjust the limits or end learning
  for that service.
- **LIF-14** When learning ends, every pattern seen during it MUST become Promoted without
  a finding, however rarely it occurred. Otherwise the rare ones would all expire together.
- **LIF-12** The end of learning MUST emit one summary log record per service with the
  number of patterns learned, listing those seen only once for review. Anything malicious
  already running is learned as normal, so this list is worth reading.
- **LIF-15** Learning progress MUST survive a restart when persistent storage is
  configured. Without it, every restart begins a new silent learning period.
- **LIF-16** After learning, when a service exceeds `max_findings_per_hour`, further
  findings MUST be grouped into one summary per service per hour, with counts per outcome.
  Denylist matches are never grouped. This covers a release that changes many paths.

### 5.4 Versions

- **LIF-20** With `version_inheritance` on (default), a new version MUST start with the
  Promoted patterns of the most recently active version of that service, marked inherited,
  and MUST skip the learning period.
- **LIF-21** Versions running side by side, as in a canary or rollback, MUST keep separate
  vocabularies. Returning to a known version MUST reuse its vocabulary.
- **LIF-22** Vocabularies of versions unseen for `version_retention` (30 days,
  provisional) MUST be removed, always keeping the most recent. Otherwise a service whose
  version is a git hash grows without limit.

Inheritance means a malicious build using only known patterns is not detected. A new
destination still is.

## 6. Output

Metrics answer "should someone look?" and logs answer "at what?".

### 6.1 Finding metric

`trace_novelty.findings` is a monotonic counter with unit `{finding}`.

| Attribute                                                          | Values                                                    |
| ------------------------------------------------------------------ | --------------------------------------------------------- |
| `trace_novelty.pattern`                                            | `destination`, `chain`, `missing_call`, `inbound`         |
| `trace_novelty.outcome`                                            | `first_seen`, `recurring`, `one_off`, `removed`, `denied` |
| `service.name`, `service.namespace`, `deployment.environment.name` | The observed service                                      |

- **OUT-1** Hashes, trace IDs, instance IDs, versions, chains and hosts MUST NOT be metric
  attributes. Each is unbounded and would create a series per finding.
- **OUT-2** An exemplar SHOULD carry the trace ID.
- **OUT-3** Each series MUST be exported with value zero before its first increment.
  Prometheus `increase()` cannot see a jump on a series that has just appeared, so an
  event that happens once would otherwise never alert.

### 6.2 Finding log

- **OUT-10** Each finding MUST produce one structured log record when a logs pipeline is
  configured, containing: pattern, outcome, readable form, pattern hash, identity including
  version, instance count, first and last seen, occurrence count and an example trace ID.
- **OUT-11** The trace ID MUST be set in the record's own trace context field so backends
  can link to the trace.
- **OUT-12** Readable forms MUST be length-limited, with control characters escaped.

The Collector creates one connector instance per pair of signal types.

- **OUT-13** The trace-to-metrics and trace-to-logs instances of one configured connector
  MUST share a single detector and vocabulary.

### 6.3 Internal telemetry

Health of the connector itself goes through the Collector's own telemetry: spans observed,
spans dropped from analysis, detector errors, unpaired spans without a destination,
suspected truncated traces, services still learning or unable to settle, vocabulary size and fraction of its cap.

- **OUT-20** These MUST be defined in `metadata.yaml` and generated with `mdatagen`.

## 7. Failure and resource limits

- **OPS-1** `ConsumeTraces` MUST NOT return an error or let a panic escape. The Collector
  passes connector errors back to the receiver, which can make clients resend data.
- **OPS-2** `ConsumeTraces` MUST NOT wait for detection. Work goes to a bounded queue; when
  it is full, the batch is skipped for analysis and counted.
- **OPS-3** The connector MUST declare that it does not mutate data.
- **OPS-4** Every in-memory structure MUST have a configured limit and eviction rule.
- **OPS-5** At `max_vocabulary_entries` (50,000 per identity, provisional) new patterns
  MUST NOT be stored, and the condition MUST be reported as a health problem. The denylist
  MUST keep working.
- **OPS-6** `Shutdown` MUST stop all goroutines and flush state within its context deadline.
- **OPS-7** Storage failure MUST degrade to in-memory operation, with a warning.
- **OPS-8** Configuration MUST be validated at startup, with errors naming the bad field.

CPU, memory and added-latency targets are set after the Step 0 measurement (section 11)
and enforced with benchmarks.

## 8. Deployment

Detection runs in its own pipeline, so exported data does not wait while whole traces are
assembled ([decision 0002](decisions/0002-separate-detection-pipeline.md)).

```yaml
receivers:
  otlp:
    protocols:
      grpc:
      http:

processors:
  memory_limiter:
    check_interval: 1s
    limit_percentage: 80
  batch:
  groupbytrace:            # Beta: needed for D2 and D3
    wait_duration: 30s

connectors:
  trace_novelty:

exporters:
  otlphttp:
    endpoint: https://otlp.example.com

service:
  pipelines:
    traces/export:
      receivers: [otlp]
      processors: [memory_limiter, batch]
      exporters: [otlphttp]
    traces/novelty:
      receivers: [otlp]
      processors: [groupbytrace]
      exporters: [trace_novelty]
    metrics/novelty:
      receivers: [trace_novelty]
      exporters: [otlphttp]
    logs/novelty:
      receivers: [trace_novelty]
      exporters: [otlphttp]
```

- **DEP-1** Documentation MUST say that detection belongs before any sampling processor.
- **DEP-2** Documentation MUST state the effect of SDK head sampling. At a 10% sample rate,
  a one-off event has a 90% chance of never being seen.
- **DEP-3** `groupbytrace` MUST NOT follow `batch`, and its wait SHOULD exceed the p99.9
  trace duration. Its default is 1s.
- **DEP-6** Overload in the detection pipeline MUST NOT block the shared receiver. The Beta
  release depends on this being shown by a load test.
- **DEP-4** The pairing window SHOULD be at least twice the longest expected trace.
- **DEP-5** Alpha supports one replica only.

An estate that exports directly from SDKs needs one Collector deployment and a changed
`OTEL_EXPORTER_OTLP_ENDPOINT` per service.

### 8.1 More than one replica

Pairing and chains need every span of a trace on one replica, so routing must be by trace
ID. That spreads each service across all replicas, and each learns only part of its
vocabulary. Routing by service name has the opposite problem: it splits traces. One routing
rule cannot satisfy both ([decision 0005](decisions/0005-scale-out.md)).

## 9. State

A vocabulary entry records: identity, pattern kind, hash, readable form, state, first and
last seen, window start, occurrence count, approximate instance count, promotion time, and
whether it was inherited.

- **STO-1** The domain MUST depend on a vocabulary repository interface, not on a storage
  product ([decision 0004](decisions/0004-storage.md)).
- **STO-2** State MUST survive a restart when persistent storage is configured. After a
  crash, losing up to one flush interval of counts is acceptable; losing a state change is
  not.
- **STO-3** Stored data MUST carry a schema version. An unknown newer version MUST NOT be
  overwritten.
- **STO-4** Corrupt state MUST be set aside, not deleted, and relearning MUST be reported.

Size depends on chain cardinality, which is unknown. Hundreds to thousands of chains per
service is comfortable; a hundred thousand suggests unbounded span names that need fixing at
source. For destinations, (number of services)² × dimension cardinality is a rough guide.

## 10. Security and privacy

| Threat                                                  | Response                                         |
| ------------------------------------------------------- | ------------------------------------------------ |
| Spans carry credentials or personal data                | DET-12, SEC-1                                    |
| An attacker trains the vocabulary by repeating a call   | LIF-2 reports it when it is promoted             |
| An attacker fills the vocabulary to blind detection     | OPS-5 reports the cap being reached              |
| An attacker pads a path with calls to hide the last one | DET-27                                           |
| Malicious text in span names reaches a log viewer       | OUT-12                                           |
| Compromised code sends no spans, or false ones          | Not detectable from traces; stated in the README |
| The vocabulary reveals internal architecture            | SEC-2                                            |

- **SEC-1** Only the attributes named in this specification may be read, and raw attribute
  values MUST NOT be logged.
- **SEC-2** Files the connector creates MUST be readable only by the Collector's user.
- **SEC-3** The connector MUST NOT make network calls of its own.

## 11. Delivery

Phase names match the Collector's stability levels.

### 11.1 Development: is the idea sound?

- **Step 0, cardinality.** Report the distinct chains in real traffic, both with every span
  and with `INTERNAL` spans excluded. No detection or storage.
- **Step 0b, destination signal.** Run the existing `service_graph` connector with virtual
  nodes and compare the set of destinations day by day. No Go code needed.

Stop or rethink if new destinations are so frequent that nobody would read them.

### 11.2 Alpha: D1

Deliverables: D1, the confidence model, learning period and inheritance, persistence, finding
metric and log, a Collector build with a container image, and a demo that injects a rogue
call into the OpenTelemetry Demo.

Exit criteria:

- Seven days on production-shaped traffic without a crash, unbounded memory or span loss.
- Injected rogue destinations detected, both one-off and repeating.
- A service started for the first time produces no findings while learning.
- Findings per service per day measured and published for each trust level.
- A panic, a full queue and a storage failure each shown not to affect exported spans.

### 11.3 Beta: D2, D3 and D7

Deliverables: D2, D3 with S1 as its acceptance test, D7, multi-replica support, a Grafana
dashboard and alert rules, a Helm chart, a tuning guide and a public `v0.1.0` release.

Exit criteria: three deployments run by other people, and published evaluation results.

### 11.4 Later

D4, D5, D8, D9 and D10; vocabulary export and import so a new environment starts warm; a
learning mode triggered from CI during a deploy; proposing the component to
`opentelemetry-collector-contrib` once it has users and a sponsor.

## 12. Evaluation

- **Findings per service per day** is the main measure, because it is what an operator
  feels. F1 on a balanced test set does not predict it.
- **Fault catalogue:** first start of a service; large release; new destination once; new destination repeating; skipped leaf call;
  skipped call with children; inserted hop; rerouted call; late spans; canary; rollback;
  low-traffic service. Each has an expected finding or an expected silence.
- **Skipped calls** MUST be simulated by not making the call. Deleting a span and attaching
  its children to the grandparent tests something else.
- **TrainTicket** allows comparison with published work. Report structural faults
  separately, because published F1 scores also include latency faults.

## 13. Risks

| Risk                                        | Severity | Mitigation                                        |
| ------------------------------------------- | -------- | ------------------------------------------------- |
| Too many findings to be useful              | High     | Confidence model, DET-25, measured before release |
| Alert storm on first start or large release | High     | Learning period, LIF-16                           |
| Chain cardinality too high                  | High     | Step 0, DET-23, OPS-5                             |
| Sampling hides one-off events               | High     | DEP-1, DEP-2                                      |
| Missing instrumentation gives wrong chains  | Medium   | Documented prerequisite, coverage telemetry       |
| Partial vocabularies across replicas        | Medium   | One replica in Alpha, decision 0005               |
| Reluctance to add a Collector               | Medium   | One deployment, isolated pipeline                 |
| Collector API changes                       | Medium   | Pinned version, reviewed on each upgrade          |
| Overlap with network security tools         | Low      | Service and chain context, see prior art          |

## 14. Open questions

| ID    | Question                                                                                                                    | Settled by                                                                                                          |
| ----- | --------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| OQ-1  | What is chain cardinality on real traffic?                                                                                  | Step 0                                                                                                              |
| OQ-2  | Does sibling order matter?                                                                                                  | Decided no (DET-24); revisit with D4                                                                                |
| OQ-3  | Readable chain in a metric or a log?                                                                                        | Decided: log (OUT-1, OUT-10)                                                                                        |
| OQ-4  | Does inheritance hide compromised builds?                                                                                   | Accepted, see 5.4                                                                                                   |
| OQ-5  | Name                                                                                                                        | Decided: `tracenoveltyconnector`                                                                                    |
| OQ-6  | Connector or processor?                                                                                                     | Decided: connector (decision 0001)                                                                                  |
| OQ-7  | Write span pairing, consume `service_graph` metrics, or adapt its code?                                                     | Step 0b; leaning towards adapting its code, keeping Apache 2.0 notices                                              |
| OQ-8  | Report new inbound callers?                                                                                                 | Accepted as D10                                                                                                     |
| OQ-9  | Should chains exclude `INTERNAL` spans? They add noise when code is refactored.                                             | Step 0                                                                                                              |
| OQ-10 | How should operators accept or reject a finding beyond editing config?                                                      | Alpha feedback                                                                                                      |
| OQ-11 | Which scale-out option?                                                                                                     | Before Beta                                                                                                         |
| OQ-12 | Which storage backend?                                                                                                      | Decided: the Collector storage extension (decision 0004); revisit if Step 0 shows a vocabulary too large for memory |
| OQ-13 | Are per-service overrides needed as well as per pattern kind?                                                               | Alpha feedback                                                                                                      |
| OQ-14 | Use `groupbytrace`, which blocks when overloaded, or assemble traces inside the connector and drop from analysis when full? | Before Beta; leaning towards inside the connector                                                                   |
| OQ-15 | Can very low-traffic services be covered, for example by learning from a longer window or an imported vocabulary?           | Alpha feedback                                                                                                      |
| OQ-16 | DET-41 lets a sender avoid D2 and D3 by adding an orphan span to each trace. Should the reachable part still be judged?     | Before Beta                                                                                                         |
