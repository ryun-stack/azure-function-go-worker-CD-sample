package main

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/azure/azure-functions-golang-worker/sdk"
	"github.com/azure/azure-functions-golang-worker/sdk/bindings"
	"github.com/azure/azure-functions-golang-worker/worker"
)

// HTTPTriggerHandler handles standard HTTP requests
func HTTPTriggerHandler(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Processing HTTP Trigger")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello from Go Worker!"))
}

func TimerTriggerHandler(ctx context.Context, timerInfo bindings.TimerInfo) error {
	slog.InfoContext(ctx, "Processing Timer Trigger")
	return nil
}

func main() {
	app := sdk.FunctionApp()
	app.HTTP("hello", HTTPTriggerHandler,
		sdk.WithMethods("GET", "POST"),
		sdk.WithAuth("anonymous"),
	)
	app.Timer("timerTrigger", TimerTriggerHandler, sdk.WithSchedule("0 0 9 * * 1"))

	worker.Start(app)
}
