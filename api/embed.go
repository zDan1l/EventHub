// Package api menyimpan kontrak OpenAPI (Swagger) EventHub.
//
// Spesifikasinya di-embed ke dalam binary memakai go:embed sehingga endpoint
// dokumentasi tetap berfungsi tanpa bergantung pada working directory saat
// aplikasi dijalankan.
package api

import _ "embed"

// OpenAPISpec adalah isi mentah api/openapi.yaml (OpenAPI 3.0.3).
//
//go:embed openapi.yaml
var OpenAPISpec []byte
