package handler

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/wb-go/wbf/ginext"
)

//go:embed static/*
var embeddedStatic embed.FS

var assetsFS fs.FS

func init() {
	sub, err := fs.Sub(embeddedStatic, "static")
	if err != nil {
		panic(err)
	}
	assetsFS = sub
}

func (h *Handler) ServeIndex(c *ginext.Context) {
	data, err := fs.ReadFile(assetsFS, "index.html")
	if err != nil {
		c.String(http.StatusInternalServerError, "index file not found")
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}