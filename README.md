# retryget

Small Go CLI that walks a list of URLs, issues HTTP GETs, and retries failures
with capped exponential backoff. Results are printed as a JSON summary so runs
can be diffed or piped into other tooling.

## Behaviour

- Every URL is tried up to `--attempts` times (default 4).
- Only 429 and 5xx responses are retried; other statuses are recorded once.
- Delay before retry n is `base * 2^(n-1)`, capped by `--max-delay` (default 2s).
- Response bodies are drained and discarded, limited to 1 MiB per request.
- Blank lines and lines starting with `#` in the input file are skipped.

## Usage

```
go install github.com/ibima/retryget@latest
retryget urls.txt --attempts 4
```

Input:

```
# dns endpoints we watch
https://resolver1.internal/health
https://resolver2.internal/health
```

Output:

```json
{
  "total": 2,
  "succeeded": 1,
  "failed": 1,
  "generated_at": "2024-06-02T09:14:07Z",
  "records": [
    {
      "url": "https://resolver1.internal/health",
      "status": 200,
      "attempts": 1,
      "duration_ms": 41,
      "body_bytes": 18,
      "ok": true
    }
  ]
}
```

Exit code is 1 when any URL fails and 2 on usage or input errors.

## Caveats

- No jitter is applied, so parallel runs against one host line up their retries.
- Redirects follow the default Go client policy; hops are not retried separately.
- TLS verification uses the standard library default and is not configurable here.

## Tests

```
go test ./...
```
