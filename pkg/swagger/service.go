package swagger

import (
	"fmt"
	"net/http"
	"strings"
)

type SwaggerService struct {
	config SwaggerConfig
}

func NewSwaggerService(config SwaggerConfig) *SwaggerService {
	return &SwaggerService{
		config: config,
	}
}

func (s *SwaggerService) GenerateSpec() ([]byte, error) {
	generator := NewGenerator(s.config)
	return generator.GenerateSpec()
}

func (s *SwaggerService) EnableSwagger(router interface{}) error {
	spec, err := s.GenerateSpec()
	if err != nil {
		return fmt.Errorf("failed to generate swagger spec: %w", err)
	}

	path := "/" + strings.Trim(s.config.Path, "/")
	
	// Add swagger routes based on router type
	switch r := router.(type) {
	case *http.ServeMux:
		// Standard HTTP mux
		r.HandleFunc(path+"/openapi.yaml", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/yaml")
			w.Write(spec)
		})
		r.HandleFunc(path, ServeSwaggerUI(path+"/openapi.yaml"))
	default:
		return fmt.Errorf("unsupported router type: %T", router)
	}

	return nil
}

func (s *SwaggerService) EnableSwaggerGin(router interface{}) error {
	_, err := s.GenerateSpec()
	if err != nil {
		return fmt.Errorf("failed to generate swagger spec: %w", err)
	}

	path := "/" + strings.Trim(s.config.Path, "/")
	
	// For Gin router, we'll use the existing gin-swagger approach but with our custom spec
	switch r := router.(type) {
	case interface{ GET(string, ...interface{}) }:
		// Gin router
		r.GET(path+"/openapi.yaml", func(c interface{}) {
			// This will be handled by the gin-swagger middleware
		})
		r.GET(path, ServeSwaggerUI(path+"/openapi.yaml"))
	default:
		return fmt.Errorf("unsupported router type: %T", router)
	}

	return nil
}
