# Trace Novelty Connector

An OpenTelemetry Collector connector that learns the normal shape of your
distributed traces and emits a metric when a trace takes a path it has not seen
before.

Latency and error alerts miss a payment that skips its fraud check, or a service
that starts calling an unknown host. Every span succeeds; only the path is wrong.

> **Status:** pre-alpha. The connector loads and accepts traces, but does not detect
> anything yet.

## Planned Features

- **New destinations:** a service calls a host it has never called before.
- **New call chains:** a request takes a route through your services that has not been observed.
- **Missing steps:** a call that normally appears in a chain is absent.

The connector will only observe. It will not block, sample or modify spans, and a
fault in it must not interrupt your telemetry.

## Building from Source

You need [Go](https://go.dev/dl/), Git and Make.

```shell
make tools   # install pinned tools into ./bin
make hooks   # enable the pre-commit checks
make check   # lint, test and scan
```

Run `make help` to list every target.

## Documentation

- [Specification](docs/specification.md): behaviour, requirements and roadmap
- [Decisions](docs/decisions): why it is built this way
- [Prior art](docs/prior-art.md): research and comparable products

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for branch, commit and pull request conventions.

## License

The connector is released under the [Apache License 2.0](LICENSE).
