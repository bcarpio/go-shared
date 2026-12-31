# ADR-001: Go Coding Standards

## Status: Accepted

## Context

go-shared publishes package `mathx` (`github.com/bcarpio/go-shared/mathx`), and other repos import it. Code reviews and generated code need one short set of Go rules that a diff can visibly follow or break. These rules cover library packages and any `main` packages or HTTP handlers added to this repo or its consumers.

## Decision

### Entry points (`main`, HTTP handlers)

1. **Log with `log/slog`, never `fmt.Println`.** Entry points create a `slog.Logger` and pass it down. `fmt.Println`, `fmt.Printf` to stdout, and `log.Println` are not used for logging.

   ```go
   logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
   logger.Info("sum computed", "a", a, "b", b, "result", mathx.Add(a, b))
   ```

2. **`context.Context` is the first parameter of I/O functions.** Any function that does network, disk or database work takes `ctx context.Context` as its first parameter and passes it on. Handlers use `r.Context()`.

### Modules (library packages such as `mathx`)

3. **Return errors, never `panic`.** Library packages report failures as an `error` return value. `panic` and `log.Fatal` are not allowed outside `main`.

   ```go
   // Divide returns a divided by b, or an error if b is zero.
   func Divide(a, b int) (int, error) {
       if b == 0 {
           return 0, errors.New("mathx: divide by zero")
       }
       return a / b, nil
   }
   ```

4. **Wrap errors with `%w`.** When adding context to an error, use `fmt.Errorf("load config: %w", err)` so callers can use `errors.Is` and `errors.As`. Do not use `%v` or `%s` for the wrapped error.

5. **Exported identifiers have doc comments.** Every exported function, type, constant and variable has a comment that starts with its name, for example `// Add returns the sum of a and b.`

6. **Do not ignore returned errors.** Assigning an error to `_` or dropping it is not allowed, except for documented best-effort calls such as `defer f.Close()` on a read-only file.

7. **Do not change an exported signature in place.** `Add` and `Multiply` are called from other repos. To change parameters or return type, add a new function and keep the old one until consumers move.

## Consequences

### Positive

- Failures surface as values that callers can test and wrap.
- Consumers of `mathx` do not break silently when the package changes.

### Tradeoffs

- Error returns add `if err != nil` checks at every call site.
- Passing a logger and context down adds parameters to some functions.

## Related ADRs

- None in this repo.

## References

- Effective Go
- Go standard library docs for `log/slog`, `errors` and `context`

Version History:
- v1.0 (2026-12-31): Initial decision
