package main

import "log/slog"

func passthrough(f func()) {
	f()
	slog.Info("peaches")
}
