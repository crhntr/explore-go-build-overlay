# Exploring the `go build --overlay` flagd

My steps were:
- build the program like normal `go build -o run && ./run`
- build the program with the overlay file `go build --overlay=overlay/passthrough.go -o run && ./run`
