package api

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed openapi.yaml
var openAPISpec []byte

const scalarPage = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Ativun API</title></head>
<body><script id="api-reference" data-url="/docs/openapi.yaml"></script><script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script></body></html>`

func registerDocs(r *gin.Engine) {
	r.GET("/docs", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(scalarPage)) })
	r.GET("/docs/openapi.yaml", func(c *gin.Context) { c.Data(http.StatusOK, "application/vnd.oai.openapi;version=3.1", openAPISpec) })
}
