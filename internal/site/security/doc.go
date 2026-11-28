// Package security provides browser security headers for the site.
//
// The exported middleware sets the site's Content-Security-Policy,
// X-Content-Type-Options, Referrer-Policy, X-Frame-Options, Permissions-Policy,
// and Strict-Transport-Security headers. The CSP allowlist permits the site's
// own stylesheet, jsDelivr-hosted HTMX and daisyUI CSS, and Cloudflare Insights
// browser analytics endpoints.
package security
