package routes

import (
	"net/http"

	"github.com/Twin-Byte-Solution/employeelist-backend/internal/config"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/handlers"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/middleware"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/repositories"
	"github.com/Twin-Byte-Solution/employeelist-backend/pkg/swagger"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
    departmentHandler *handlers.DepartmentHandler,
    userRepo repositories.UserRepository,
	cfg *config.Config,
) *gin.Engine {
	r := gin.Default()

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	r.Use(cors.New(corsConfig))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API routes
	api := r.Group("/api")
	{
		// Public routes (no authentication required)
		public := api.Group("")
		{
			// Health check
			public.GET("/health", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"status": "ok"})
			})
			
			// Setup authentication routes
			SetupAuthRoutes(public, nil, authHandler, userHandler)
		}

		// Protected routes (require authentication and active status)
		protected := api.Group("")
		protected.Use(authHandler.AuthMiddleware())
		protected.Use(middleware.RequireActiveUser(userRepo)) // Check user status before allowing any actions
		{
			// Setup authentication routes (protected)
			SetupAuthRoutes(nil, protected, authHandler, userHandler)
			
			// Setup user routes
			SetupUserRoutes(protected, userHandler)
			
            // Setup department routes (admin only)
            if departmentHandler != nil {
                SetupDepartmentRoutes(protected, departmentHandler, userRepo)
            }
		}
	}

	// Initialize and enable Swagger
	swaggerService := swagger.NewSwaggerService(swagger.SwaggerConfig{
		Title:       "Employee List API",
		Description: "A comprehensive user management API with JWT authentication",
		Version:     "1.0.0",
		Path:        "/docs",
		Servers: []swagger.SwaggerServer{
			{URL: "http://localhost:" + cfg.ServerPort + "/api", Description: "Development Server"},
			{URL: "https://api.employeelist.com/api", Description: "Production Server"},
		},
	})

	// Add Swagger routes
	spec, err := swaggerService.GenerateSpec()
	if err != nil {
		// Log error but don't fail
		panic("Failed to generate Swagger spec: " + err.Error())
	}

	// Serve Swagger spec
	r.GET("/docs/openapi.yaml", func(c *gin.Context) {
		c.Header("Content-Type", "application/yaml")
		c.String(200, string(spec))
	})

	// Serve Swagger UI
	r.GET("/docs", func(c *gin.Context) {
		swaggerHTML := getSwaggerHTML()
		c.Header("Content-Type", "text/html")
		c.String(200, swaggerHTML)
	})

	return r
}

func getSwaggerHTML() string {
	return `<!DOCTYPE html>
<html>
<head>
    <title>Employee List API Documentation</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-standalone-preset.js"></script>
    <script>
        // Persist and inject bearer token automatically
        function setAuthHeader(request) {
          try {
            var token = localStorage.getItem('access_token');
            if (token) {
              request.headers = request.headers || {};
              request.headers['Authorization'] = 'Bearer ' + token;
            }
          } catch (e) {}
          return request;
        }

        function captureAuthTokens(response) {
          try {
            var isAuthEndpoint = /\/auth\/(login|refresh)$/i.test(response.url || '');
            if (isAuthEndpoint && response.status === 200 && response.data) {
              var data = response.data;
              // Expected shape: { data: { access_token, refresh_token } }
              var token = (data && data.data && data.data.access_token) || data.access_token;
              var refresh = (data && data.data && data.data.refresh_token) || data.refresh_token;
              if (token) {
                localStorage.setItem('access_token', token);
              }
              if (refresh) {
                localStorage.setItem('refresh_token', refresh);
              }
            }
          } catch (e) {}
          return response;
        }

        const ui = SwaggerUIBundle({
          url: '/docs/openapi.yaml',
          dom_id: '#swagger-ui',
          deepLinking: true,
          presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
          plugins: [SwaggerUIBundle.plugins.DownloadUrl],
          layout: 'StandaloneLayout',
          requestInterceptor: setAuthHeader,
          responseInterceptor: captureAuthTokens,
        })
    </script>
</body>
</html>`
}
