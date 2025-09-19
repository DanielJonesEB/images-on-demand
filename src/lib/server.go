package lib

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"on-demand-container-registry/src/handlers"
	"on-demand-container-registry/src/services"
)

type Server struct {
	config    *Config
	logger    *slog.Logger
	server    *http.Server
	mux       *http.ServeMux
	registryService *services.RegistryService
}

func NewServer(config *Config, logger *slog.Logger, registryService *services.RegistryService) *Server {
	s := &Server{
		config:          config,
		logger:          logger,
		mux:             http.NewServeMux(),
		registryService: registryService,
	}

	s.setupRoutes()
	s.setupHTTPServer()

	return s
}

func (s *Server) setupRoutes() {
	versionHandler := handlers.NewVersionHandler()
	manifestHandler := handlers.NewManifestHandler(s.registryService)
	blobHandler := handlers.NewBlobHandler(s.registryService)
	tagsHandler := handlers.NewTagsHandler(s.registryService)
	healthHandler := handlers.NewHealthHandler(s.registryService)

	s.mux.HandleFunc("/v2/", s.routeV2Handler(versionHandler, manifestHandler, blobHandler, tagsHandler))
	s.mux.HandleFunc("/health", healthHandler.ServeHTTP)
}

func (s *Server) routeV2Handler(
	versionHandler *handlers.VersionHandler,
	manifestHandler *handlers.ManifestHandler,
	blobHandler *handlers.BlobHandler,
	tagsHandler *handlers.TagsHandler,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/v2")

		if path == "" || path == "/" {
			versionHandler.ServeHTTP(w, r)
			return
		}

		if s.matchesPattern(path, `/[^/]+/manifests/[^/]+`) {
			manifestHandler.ServeHTTP(w, r)
			return
		}

		if s.matchesPattern(path, `/[^/]+/blobs/[^/]+`) {
			blobHandler.ServeHTTP(w, r)
			return
		}

		if s.matchesPattern(path, `/[^/]+/tags/list`) {
			tagsHandler.ServeHTTP(w, r)
			return
		}

		http.NotFound(w, r)
	}
}

func (s *Server) matchesPattern(path, pattern string) bool {
	matched, err := regexp.MatchString("^"+pattern+"$", path)
	if err != nil {
		s.logger.Error("Regex pattern error", "pattern", pattern, "error", err)
		return false
	}
	return matched
}

func (s *Server) setupHTTPServer() {
	s.server = &http.Server{
		Addr:         s.config.GetServerAddr(),
		Handler:      s.withLogging(s.mux),
		ReadTimeout:  time.Duration(s.config.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(s.config.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(s.config.Server.IdleTimeout) * time.Second,
	}
}

func (s *Server) withLogging(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		lrw := &loggingResponseWriter{
			ResponseWriter: w,
			statusCode:     200,
		}

		defer func() {
			s.logger.Info("HTTP request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", lrw.statusCode,
				"duration", time.Since(start),
				"remote_addr", r.RemoteAddr,
				"user_agent", r.UserAgent(),
			)
		}()

		handler.ServeHTTP(lrw, r)
	})
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func (s *Server) Start() error {
	s.logger.Info("Starting server", "addr", s.server.Addr)
	return s.server.ListenAndServe()
}

func (s *Server) Stop(ctx context.Context) error {
	s.logger.Info("Shutting down server")
	return s.server.Shutdown(ctx)
}

func (s *Server) GetAddr() string {
	return s.server.Addr
}

func (s *Server) GetHandler() http.Handler {
	return s.withLogging(s.mux)
}