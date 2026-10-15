# logging

I use this package to give all my Lambdas the same JSON log format.

## File

[logging.go](./logging.go) contains `Setup`:

1. Create a handler that writes JSON to standard output.
2. Create a logger using that handler.
3. Make it the default logger for calls such as `slog.Info`, `slog.Warn` and `slog.Error`.

## Where it fits

Each Lambda calls `logging.Setup()` once at startup in its `cmd/` entry point.

Lambda sends the output to CloudWatch automatically; this package makes no AWS SDK calls. JSON keeps fields such as `level` and `msg` separate, so I can filter them in Logs Insights.
