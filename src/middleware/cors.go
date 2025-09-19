package middleware

import (
	"net/http"
	"strconv"
	"strings"
)

// CORSConfig holds configuration for CORS middleware
type CORSConfig struct {
	// AllowedOrigins is a list of origins that may access the resource.
	// Use ["*"] to allow any origin.
	AllowedOrigins []string

	// AllowedMethods is a list of methods allowed when accessing the resource.
	// Default: GET, HEAD, PUT, PATCH, POST, DELETE
	AllowedMethods []string

	// AllowedHeaders is list of non simple headers allowed in requests.
	// Default: Authorization, Content-Type, Docker-Content-Digest
	AllowedHeaders []string

	// ExposedHeaders indicates which headers are safe to expose to the API of a CORS API specification
	// Default: Docker-Content-Digest, Docker-Distribution-API-Version, Location, Range, Content-Length
	ExposedHeaders []string

	// AllowCredentials indicates whether the request can include user credentials
	// Default: false
	AllowCredentials bool

	// MaxAge indicates how long (in seconds) the results of a preflight request can be cached
	// Default: 86400 (24 hours)
	MaxAge int
}

// DefaultCORSConfig returns a default CORS configuration suitable for container registries
func DefaultCORSConfig() *CORSConfig {
	return &CORSConfig{
		AllowedOrigins: []string{"*"}, // Allow all origins by default for registry access
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodHead,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"Authorization",
			"Content-Type",
			"Docker-Content-Digest",
			"Accept",
			"Accept-Encoding",
			"User-Agent",
			"Range",
		},
		ExposedHeaders: []string{
			"Docker-Content-Digest",
			"Docker-Distribution-API-Version",
			"Location",
			"Range",
			"Content-Length",
			"Content-Type",
			"Retry-After",
		},
		AllowCredentials: false, // Container registries typically don't need credentials in CORS
		MaxAge:           86400, // 24 hours
	}
}

// StrictCORSConfig returns a more restrictive CORS configuration
func StrictCORSConfig(allowedOrigins []string) *CORSConfig {
	config := DefaultCORSConfig()
	config.AllowedOrigins = allowedOrigins
	config.AllowCredentials = true
	return config
}

// CORS returns a CORS middleware with the given configuration
func CORS(config *CORSConfig) func(http.Handler) http.Handler {
	if config == nil {
		config = DefaultCORSConfig()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			// Handle preflight requests
			if r.Method == http.MethodOptions {
				handlePreflight(w, r, config, origin)
				return
			}

			// Handle actual requests
			handleActualRequest(w, r, config, origin)
			next.ServeHTTP(w, r)
		})
	}
}

// handlePreflight handles CORS preflight requests
func handlePreflight(w http.ResponseWriter, r *http.Request, config *CORSConfig, origin string) {
	// Check if origin is allowed
	if !isOriginAllowed(origin, config.AllowedOrigins) {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	// Access-Control-Allow-Origin
	if origin != "" {
		if containsString(config.AllowedOrigins, "*") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
	}

	// Access-Control-Allow-Methods
	requestedMethod := r.Header.Get("Access-Control-Request-Method")
	if requestedMethod != "" && isMethodAllowed(requestedMethod, config.AllowedMethods) {
		w.Header().Set("Access-Control-Allow-Methods", strings.Join(config.AllowedMethods, ", "))
	}

	// Access-Control-Allow-Headers
	requestedHeaders := r.Header.Get("Access-Control-Request-Headers")
	if requestedHeaders != "" {
		headerList := parseHeaderList(requestedHeaders)
		if areHeadersAllowed(headerList, config.AllowedHeaders) {
			w.Header().Set("Access-Control-Allow-Headers", strings.Join(config.AllowedHeaders, ", "))
		}
	}

	// Access-Control-Allow-Credentials
	if config.AllowCredentials {
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}

	// Access-Control-Max-Age
	if config.MaxAge > 0 {
		w.Header().Set("Access-Control-Max-Age", strconv.Itoa(config.MaxAge))
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleActualRequest handles actual CORS requests
func handleActualRequest(w http.ResponseWriter, r *http.Request, config *CORSConfig, origin string) {
	// Check if origin is allowed
	if !isOriginAllowed(origin, config.AllowedOrigins) {
		return // Don't add CORS headers for disallowed origins
	}

	// Access-Control-Allow-Origin
	if origin != "" {
		if containsString(config.AllowedOrigins, "*") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		} else {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
	}

	// Access-Control-Expose-Headers
	if len(config.ExposedHeaders) > 0 {
		w.Header().Set("Access-Control-Expose-Headers", strings.Join(config.ExposedHeaders, ", "))
	}

	// Access-Control-Allow-Credentials
	if config.AllowCredentials {
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}

	// Add Vary header for proper caching
	w.Header().Add("Vary", "Origin")
}

// isOriginAllowed checks if the given origin is allowed
func isOriginAllowed(origin string, allowedOrigins []string) bool {
	if origin == "" {
		return true // Allow requests without Origin header
	}

	for _, allowedOrigin := range allowedOrigins {
		if allowedOrigin == "*" || allowedOrigin == origin {
			return true
		}
		// Support wildcard subdomains (e.g., "*.example.com")
		if strings.HasPrefix(allowedOrigin, "*.") {
			domain := strings.TrimPrefix(allowedOrigin, "*.")
			if strings.HasSuffix(origin, "."+domain) || origin == domain {
				return true
			}
		}
	}

	return false
}

// isMethodAllowed checks if the given method is allowed
func isMethodAllowed(method string, allowedMethods []string) bool {
	return containsString(allowedMethods, strings.ToUpper(method))
}

// areHeadersAllowed checks if all requested headers are allowed
func areHeadersAllowed(requestedHeaders, allowedHeaders []string) bool {
	for _, header := range requestedHeaders {
		if !isHeaderAllowed(header, allowedHeaders) {
			return false
		}
	}
	return true
}

// isHeaderAllowed checks if a single header is allowed
func isHeaderAllowed(header string, allowedHeaders []string) bool {
	header = strings.ToLower(header)

	// Simple headers are always allowed
	simpleHeaders := []string{
		"accept",
		"accept-language",
		"content-language",
		"content-type",
	}

	if containsStringIgnoreCase(simpleHeaders, header) {
		// For Content-Type, only simple values are allowed
		if header == "content-type" {
			return true // We'll be permissive here
		}
		return true
	}

	return containsStringIgnoreCase(allowedHeaders, header)
}

// parseHeaderList parses a comma-separated list of headers
func parseHeaderList(headerList string) []string {
	headers := strings.Split(headerList, ",")
	for i, header := range headers {
		headers[i] = strings.TrimSpace(header)
	}
	return headers
}

// containsString checks if a slice contains a string (case-sensitive)
func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// containsStringIgnoreCase checks if a slice contains a string (case-insensitive)
func containsStringIgnoreCase(slice []string, item string) bool {
	item = strings.ToLower(item)
	for _, s := range slice {
		if strings.ToLower(s) == item {
			return true
		}
	}
	return false
}