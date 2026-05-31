package main

import "log/slog"

func passthrough(f func()) {
	f()
	f()
	slog.Info("info")
	f()
}
