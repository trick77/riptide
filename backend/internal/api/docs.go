package api

import (
	"net/http"

	"github.com/trick77/ship/kit/httpx"

	spec "github.com/trick77/riptide/api"
)

// specETag is the spec's hash, computed once: the bytes are embedded in the
// binary and cannot change while it runs.
var specETag = httpx.ETag(spec.OpenAPISpec)

// openapiSpec serves the contract itself.
func (d Deps) openapiSpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=300")
	if httpx.NotModified(w, r, specETag) {
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(spec.OpenAPISpec)
}

// docsHTML is Swagger UI, loaded from a CDN and pointed at the spec route.
// The script is third-party and runs on this origin, and "Try it out" is on:
// a bearer typed into that panel is readable by it. That token is the
// caller's own team key, so the page is served anyway, on the same reasoning
// as noergler's.
const docsHTML = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Riptide — API</title>
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css" />
  </head>
  <body>
    <div id="app"></div>
    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
      window.ui = SwaggerUIBundle({ url: '/openapi.yaml', dom_id: '#app' })
    </script>
  </body>
</html>
`

// docs serves the API reference page.
func (d Deps) docs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write([]byte(docsHTML))
}
