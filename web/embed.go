package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:receive
var receiveRoot embed.FS

// ReceiveFS is the static receive UI.
func ReceiveFS() http.FileSystem {
	sub, err := fs.Sub(receiveRoot, "receive")
	if err != nil {
		panic(err)
	}
	return http.FS(sub)
}
