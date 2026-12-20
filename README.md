# Retry Steps

Plan exponential retry delays under a total waiting budget.

**Go 1.22+** · Standard library · Capped backoff

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a capped retry. To try your own data, send one JSON object to standard input.

```json
{"base":20,"cap":50,"budget":120,"retries":5}
```

The result is written to standard output.

```json
[20,40,50]
```

## How it works

Delays are milliseconds between retries. Start at the base, double until hitting the cap and stop before spending more than the budget. This deterministic schedule excludes execution time and jitter.

Read [the implementation](delays.go) and [the test cases](delays_test.go) together. The tests also cover a zero budget and an invalid cap. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Add randomized jitter with an injectable random source for tests.
