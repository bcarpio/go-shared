# go-shared
Synthetic Go PRODUCER for cross-repo symbol resolution (ADR-056). Package `mathx`
exports `Add`/`Multiply`; `go-consumer` calls them across the repo boundary.

## About

This is a synthetic test fixture for [OutcomeOps](https://github.com/bcarpio/outcome-ops-ai-assist), used to test cross-repo symbol resolution. It pairs with [`go-consumer`](https://github.com/bcarpio/go-consumer). Licensed under the [Apache License 2.0](LICENSE).
