module faisceau

go 1.24

require (
	github.com/jchv/go-webview2 v0.0.0
	go.bug.st/serial v1.6.4
	golang.org/x/sys v0.19.0
)

require github.com/creack/goselect v0.1.2 // indirect

replace (
	github.com/jchv/go-webview2 => ./tiers/webview2
	go.bug.st/serial => ./tiers/serial
)
