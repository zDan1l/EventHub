package route

import (
	"eventhub/api"

	"github.com/gofiber/fiber/v2"
)

// Jalur dokumentasi sengaja berada di luar grup /api agar tidak ikut terkena
// middleware RequireJSON dan tetap bisa dibuka langsung lewat browser.
const (
	docsUIPath   = "/docs"
	docsSpecPath = "/openapi.yaml"
)

// registerDocsRoutes menyajikan kontrak OpenAPI beserta tampilan Swagger UI-nya.
func registerDocsRoutes(app *fiber.App) {
	// Spesifikasi mentah: dipakai Swagger UI, dan bisa diunduh / diimpor ke
	// Postman maupun editor.swagger.io.
	app.Get(docsSpecPath, func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "application/yaml; charset=utf-8")
		return c.Send(api.OpenAPISpec)
	})

	app.Get(docsUIPath, func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
		return c.SendString(swaggerUIPage)
	})
}

// swaggerUIPage memuat Swagger UI dari CDN. Aset UI-nya sengaja tidak ikut
// disimpan di repositori supaya tidak menitipkan ±1 MB berkas pihak ketiga.
// Konsekuensinya halaman ini butuh koneksi internet; bila CDN tidak dapat
// dihubungi, pesan cadangan di bawah akan tampil beserta tautan ke spesifikasi
// mentah yang selalu tersedia secara lokal.
const swaggerUIPage = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>EventHub API — Dokumentasi</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
  <style>
    body { margin: 0; background: #fafafa; }
    #fallback {
      font-family: system-ui, -apple-system, Segoe UI, sans-serif;
      max-width: 40rem; margin: 4rem auto; padding: 1.5rem 2rem;
      border: 1px solid #e3e3e3; border-radius: 8px; background: #fff; color: #333;
    }
    #fallback h1 { font-size: 1.25rem; margin-top: 0; }
    #fallback code { background: #f1f1f1; padding: .15rem .35rem; border-radius: 4px; }
  </style>
</head>
<body>
  <div id="fallback">
    <h1>Swagger UI gagal dimuat</h1>
    <p>
      Tampilan Swagger UI diambil dari CDN, jadi halaman ini memerlukan koneksi
      internet. Spesifikasinya sendiri tetap tersedia secara lokal:
    </p>
    <p><a href="/openapi.yaml"><code>GET /openapi.yaml</code></a></p>
    <p>
      Tanpa internet, berkas <code>api/openapi.yaml</code> bisa dibuka langsung
      di editor (VS Code dengan ekstensi OpenAPI) atau diimpor ke Postman.
    </p>
  </div>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js" crossorigin></script>
  <script>
    window.addEventListener('load', function () {
      if (typeof SwaggerUIBundle !== 'function') return; // CDN tidak terjangkau
      document.getElementById('fallback').remove();
      SwaggerUIBundle({
        url: '/openapi.yaml',
        dom_id: '#swagger-ui',
        deepLinking: true,
        displayRequestDuration: true,
        docExpansion: 'none',
        filter: true,
        tryItOutEnabled: true,
        persistAuthorization: true
      });
    });
  </script>
</body>
</html>
`
