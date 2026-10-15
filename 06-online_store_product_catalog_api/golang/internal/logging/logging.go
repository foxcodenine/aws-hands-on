package logging

import (
	"log/slog"
	"os"
)

// Setup makes the default logger write JSON to standard output.
// Lambda sends this output to CloudWatch, where JSON fields can be searched.
func Setup() {

	// Step 1: create a handler that writes JSON to standard output.
	writeJSONToStdout := slog.NewJSONHandler(os.Stdout, nil)

	// Step 2: create a logger using that handler.
	logger := slog.New(writeJSONToStdout)

	// Step 3: use this logger for calls such as slog.Info and slog.Error.
	slog.SetDefault(logger)
}
