# Contributing

Changes reach `main` through a pull request with passing checks.

## Branches

Name branches `<type>/<topic>`, for example `feat/domain-chain`.

| Type       | Use for                            |
| ---------- | ---------------------------------- |
| `feat`     | New behaviour                      |
| `fix`      | A bug fix                          |
| `docs`     | Documentation only                 |
| `refactor` | Restructuring, no change in result |
| `test`     | Tests only                         |
| `chore`    | Tooling, CI and dependencies       |

## Commits and pull requests

Commit messages and pull request titles follow
[Conventional Commits](https://www.conventionalcommits.org), with the layer or component as
the scope: `feat(domain): add chain`.

- Sign commits.
- Keep each pull request to one idea.
- Cite the [specification](docs/specification.md) requirements it covers, such as DET-20.
- Merge with a merge commit, which keeps the original signatures.

## Before opening a pull request

```shell
make tools
make hooks
make -j4 check
make fuzz        # when changing parsing or encoding
```

CI runs the same targets as separate checks. Total test coverage must be at least 95%.
