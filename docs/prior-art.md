# Prior art

Items marked † come from early research notes and have not been checked against the
source.

## Position

First-seen detection is an established technique in security products. We found no
OpenTelemetry Collector component that learns trace structure and reports departures from
it. That is an absence of evidence from searches, not proof that none exists.

## First-seen detection in products

| Product                                                                                                        | What it does                                                                                           | Difference                                                 |
| -------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------- |
| [Elastic Security, new terms rules](https://www.elastic.co/docs/solutions/security/detect-and-alert/new-terms) | Alerts when a value has not appeared in a history window                                               | Documented for security indices; no notion of a call chain |
| [Datadog Cloud SIEM, new value rules](https://docs.datadoghq.com/security/detection_rules/)                    | Alerts on attribute values not seen during a learning period                                           | Works on logs and events                                   |
| Lacework FortiCNAPP                                                                                            | Reported to alert on outbound connections to domains not seen for 90 days; seen in search results only | Network view, no chain                                     |
| [ServiceDNA](https://github.com/varuns2903/servicedna)                                                         | Alerts when traces show a dependency that was not declared                                             | Baseline is written by hand; pairwise edges                |
| Cilium Tetragon †                                                                                              | Kernel-level view of processes and connections                                                         | Sees pod and IP, not the request path                      |
| Grafana Cloud IRM †                                                                                            | Service dependencies declared by hand                                                                  | Not learned                                                |
| New Relic, Dynatrace, Datadog APM, Instana, Honeycomb, Chronosphere, Dash0 †                                   | Dependency maps, latency and error anomalies                                                           | No structural novelty alert found                          |

A user who can already write a new-terms rule over span data gets part of D1. What this
project adds is chain context, missing-call detection, a confidence model aware of
versions, and independence from any backend.

## Collector components

| Component                     | Relevance                                                                                                     |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `service_graph` connector     | Pairs client and server spans and infers virtual nodes. Emits rate, errors and duration per edge; no novelty. |
| `groupbytrace` processor      | Holds spans until a trace is likely complete. Beta stability.                                                 |
| `loadbalancing` exporter      | Routes by trace ID, service and other keys.                                                                   |
| `isolationforest` processor † | Anomaly scores from numeric features, not structure.                                                          |

No proposal for a novelty component was found in contrib's issues †. #18526 and #23569
(Alertmanager integration) are adjacent, and #41816 (enrichment processor) shows how new
components are assessed †.

## Research

| Work                                                       | Approach                                                 |
| ---------------------------------------------------------- | -------------------------------------------------------- |
| [ChainLSTM](https://arxiv.org/abs/2607.10156) (2026)       | Encodes each event as endpoint plus root-to-span chain   |
| TraceAnomaly (ISSRE 2020) †                                | Deep Bayesian network per service                        |
| DeepTraLog (ICSE 2022) †                                   | Graph neural network over traces and logs                |
| TraceCRL †                                                 | Contrastive learning over call graphs                    |
| ServiceAnomaly (JSS 2023) †                                | Context propagation graph with profiling metrics         |
| TraceSieve (ISSRE 2023) †                                  | Separates processing, waiting and structural anomalies   |
| [TADBench](https://ieeexplore.ieee.org/document/11205331/) | Benchmark and empirical study of trace anomaly detection |
| Lincyaw/ad †                                               | Graph attention network                                  |
