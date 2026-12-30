# 0001: Build a Collector connector in a standalone repository

Status: accepted

## Context and problem statement

Detection needs traces from every service and must work with any tracing backend.

## Considered options

- Integrate with each backend's API.
- A Collector processor.
- A Collector connector.

## Decision outcome

A connector, written in Go. It consumes one signal and produces another, which is exactly
the connector contract, and one OTLP integration serves every backend. A processor would
only be needed to annotate spans, which is a non-goal. The repository is standalone;
contributing to contrib stays possible later.

### Consequences

- Users need a Collector and a build that includes this component.
- Findings lag behind the traffic, since nothing is blocked.
