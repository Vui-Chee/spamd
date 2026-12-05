module spamd

go 1.25

require (
	github.com/alecthomas/chroma/v2 v2.14.0
	github.com/gorilla/websocket v1.5.1
	github.com/yuin/goldmark v1.7.4
	github.com/yuin/goldmark-emoji v1.0.3
	github.com/yuin/goldmark-highlighting v0.0.0-20220208100518-594be1970594
)

require (
	github.com/alecthomas/chroma v0.10.0 // indirect
	github.com/dlclark/regexp2 v1.11.0 // indirect
	golang.org/x/net v0.17.0 // indirect
)

replace (
	github.com/alecthomas/chroma/v2 => github.com/alecthomas/chroma/v2 v2.14.0
	golang.org/x/net => golang.org/x/net v0.17.0
)
