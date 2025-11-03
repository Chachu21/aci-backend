package swagger

import (
	"net/http"

	"gopkg.in/yaml.v3"
)

type SwaggerGenerator struct {
	baseSpec map[string]interface{}
}

type SwaggerConfig struct {
	Title       string
	Description string
	Version     string
	Path        string
	Servers     []SwaggerServer
}

type SwaggerServer struct {
	URL         string
	Description string
}

func NewGenerator(config SwaggerConfig) *SwaggerGenerator {
	return &SwaggerGenerator{
		baseSpec: getBaseSpec(config),
	}
}

func (g *SwaggerGenerator) GenerateSpec() ([]byte, error) {
	// Add API paths
	paths := map[string]interface{}{
		"/auth/login": map[string]interface{}{
			"post": map[string]interface{}{
				"summary":     "Login user",
				"description": "Authenticate user and return JWT tokens",
				"tags":        []string{"authentication"},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/LoginRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Login successful",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/AuthResponseWrapper",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid request",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Invalid credentials",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
		},
		"/auth/refresh": map[string]interface{}{
			"post": map[string]interface{}{
				"summary":     "Refresh access token",
				"description": "Generate new access token using refresh token",
				"tags":        []string{"authentication"},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/RefreshTokenRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Token refreshed successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/AuthResponseWrapper",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid request",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"401": map[string]interface{}{
						"description": "Invalid refresh token",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
		},
		"/users": map[string]interface{}{
			"get": map[string]interface{}{
				"summary":     "Get all users",
				"description": "Retrieve a list of all users",
				"tags":        []string{"users"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Users retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/UsersResponse",
								},
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
			"post": map[string]interface{}{
				"summary":     "Create new user",
				"description": "Create a new user account",
				"tags":        []string{"users"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/CreateUserRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"201": map[string]interface{}{
						"description": "User created successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/UserResponse",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid request data",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"409": map[string]interface{}{
						"description": "User already exists",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
		},
		"/users/{id}": map[string]interface{}{
			"get": map[string]interface{}{
				"summary":     "Get user by ID",
				"description": "Retrieve a specific user by their ID",
				"tags":        []string{"users"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
                "parameters": []map[string]interface{}{
                    {
                        "name":        "id",
                        "in":          "path",
                        "required":    true,
                        "description": "User ID",
                        "schema": map[string]interface{}{
                            "type": "string",
                            "format": "uuid",
                            "example": "7a0a4aa5-3d0a-4c7e-9f2b-1234567890ab",
                        },
                    },
                },
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "User retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/UserResponse",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid user ID",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "User not found",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
			"put": map[string]interface{}{
				"summary":     "Update user information",
				"description": "Update user details (name, email, role)",
				"tags":        []string{"users"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
                "parameters": []map[string]interface{}{
                    {
                        "name":        "id",
                        "in":          "path",
                        "required":    true,
                        "description": "User ID",
                        "schema": map[string]interface{}{
                            "type": "string",
                            "format": "uuid",
                            "example": "7a0a4aa5-3d0a-4c7e-9f2b-1234567890ab",
                        },
                    },
                },
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/UpdateUserRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "User updated successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/UserResponse",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid request data",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "User not found",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"409": map[string]interface{}{
						"description": "Email already exists",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
			"delete": map[string]interface{}{
				"summary":     "Delete user",
				"description": "Delete a user account",
				"tags":        []string{"users"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
                "parameters": []map[string]interface{}{
                    {
                        "name":        "id",
                        "in":          "path",
                        "required":    true,
                        "description": "User ID",
                        "schema": map[string]interface{}{
                            "type": "string",
                            "format": "uuid",
                            "example": "7a0a4aa5-3d0a-4c7e-9f2b-1234567890ab",
                        },
                    },
                },
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "User deleted successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/MessageResponse",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid user ID",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "User not found",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
		},
		"/users/role/{role}": map[string]interface{}{
			"get": map[string]interface{}{
				"summary":     "Get users by role",
				"description": "Retrieve users filtered by role",
				"tags":        []string{"users"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
				"parameters": []map[string]interface{}{
					{
						"name":        "role",
						"in":          "path",
						"required":    true,
						"description": "User role",
						"schema": map[string]interface{}{
							"type": "string",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Users retrieved successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/UsersResponse",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid role parameter",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
		},
		"/users/forgot-password": map[string]interface{}{
			"post": map[string]interface{}{
				"summary":     "Forgot password",
				"description": "Send password reset email",
				"tags":        []string{"users"},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/ForgotPasswordRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Password reset email sent",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/MessageResponse",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid request data",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
		},
		"/users/{id}/password": map[string]interface{}{
			"put": map[string]interface{}{
				"summary":     "Change password",
				"description": "Change user password (requires current password)",
				"tags":        []string{"users"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "User ID",
						"schema": map[string]interface{}{
							"type": "string",
							"format": "uuid",
						},
					},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/ChangePasswordRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Password changed successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/MessageResponse",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid request data or incorrect current password",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "User not found",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
		},
		"/users/{id}/reset-password": map[string]interface{}{
			"put": map[string]interface{}{
				"summary":     "Reset password",
				"description": "Reset user password (admin function)",
				"tags":        []string{"users"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "User ID",
						"schema": map[string]interface{}{
							"type": "string",
							"format": "uuid",
						},
					},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/ResetPasswordRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Password reset successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/MessageResponse",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid request data",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "User not found",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
		},
		"/users/{id}/status": map[string]interface{}{
			"put": map[string]interface{}{
				"summary":     "Update user status",
				"description": "Update user active/inactive status",
				"tags":        []string{"users"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
				"parameters": []map[string]interface{}{
					{
						"name":        "id",
						"in":          "path",
						"required":    true,
						"description": "User ID",
						"schema": map[string]interface{}{
							"type": "string",
							"format": "uuid",
						},
					},
				},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{
								"$ref": "#/components/schemas/UpdateStatusRequest",
							},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "User status updated successfully",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/MessageResponse",
								},
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Invalid request data",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "User not found",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Internal server error",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"$ref": "#/components/schemas/ErrorResponse",
								},
							},
						},
					},
				},
			},
		},
        // Departments
        "/departments": map[string]interface{}{
            "get": map[string]interface{}{
                "summary":     "List departments",
                "description": "Get departments with pagination and optional search",
                "tags":        []string{"departments"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
                "parameters": []map[string]interface{}{
                    {"name": "page", "in": "query", "schema": map[string]interface{}{"type": "integer"}},
                    {"name": "limit", "in": "query", "schema": map[string]interface{}{"type": "integer"}},
                    {"name": "search", "in": "query", "schema": map[string]interface{}{"type": "string"}},
                },
                "responses": map[string]interface{}{
                    "200": map[string]interface{}{
                        "description": "Departments retrieved successfully",
                        "content": map[string]interface{}{
                            "application/json": map[string]interface{}{
                                "schema": map[string]interface{}{
                                    "$ref": "#/components/schemas/DepartmentsResponse",
                                },
                            },
                        },
                    },
                },
            },
            "post": map[string]interface{}{
                "summary":     "Create department",
                "description": "Create a new department",
                "tags":        []string{"departments"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
                "requestBody": map[string]interface{}{
                    "required": true,
                    "content": map[string]interface{}{
                        "application/json": map[string]interface{}{
                            "schema": map[string]interface{}{
                                "$ref": "#/components/schemas/CreateDepartmentRequest",
                            },
                        },
                    },
                },
                "responses": map[string]interface{}{
                    "201": map[string]interface{}{
                        "description": "Department created successfully",
                        "content": map[string]interface{}{
                            "application/json": map[string]interface{}{
                                "schema": map[string]interface{}{
                                    "$ref": "#/components/schemas/DepartmentResponse",
                                },
                            },
                        },
                    },
                    "400": map[string]interface{}{
                        "description": "Invalid request data",
                        "content": map[string]interface{}{
                            "application/json": map[string]interface{}{
                                "schema": map[string]interface{}{
                                    "$ref": "#/components/schemas/ErrorResponse",
                                },
                            },
                        },
                    },
                },
            },
        },
        "/departments/all": map[string]interface{}{
            "get": map[string]interface{}{
                "summary":     "List all departments",
                "description": "Get all departments",
                "tags":        []string{"departments"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
                "responses": map[string]interface{}{
                    "200": map[string]interface{}{
                        "description": "Departments retrieved successfully",
                        "content": map[string]interface{}{
                            "application/json": map[string]interface{}{
                                "schema": map[string]interface{}{
                                    "$ref": "#/components/schemas/DepartmentsResponse",
                                },
                            },
                        },
                    },
                },
            },
        },
        "/departments/{id}": map[string]interface{}{
            "get": map[string]interface{}{
                "summary":     "Get department",
                "description": "Get department by ID",
                "tags":        []string{"departments"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
                "parameters": []map[string]interface{}{
                    {"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string", "format": "uuid"}},
                },
                "responses": map[string]interface{}{
                    "200": map[string]interface{}{
                        "description": "Department retrieved successfully",
                        "content": map[string]interface{}{
                            "application/json": map[string]interface{}{
                                "schema": map[string]interface{}{
                                    "$ref": "#/components/schemas/DepartmentResponse",
                                },
                            },
                        },
                    },
                    "404": map[string]interface{}{
                        "description": "Department not found",
                        "content": map[string]interface{}{
                            "application/json": map[string]interface{}{
                                "schema": map[string]interface{}{
                                    "$ref": "#/components/schemas/ErrorResponse",
                                },
                            },
                        },
                    },
                },
            },
            "put": map[string]interface{}{
                "summary":     "Update department",
                "description": "Update a department by ID",
                "tags":        []string{"departments"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
                "parameters": []map[string]interface{}{
                    {"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string", "format": "uuid"}},
                },
                "requestBody": map[string]interface{}{
                    "required": true,
                    "content": map[string]interface{}{
                        "application/json": map[string]interface{}{
                            "schema": map[string]interface{}{
                                "$ref": "#/components/schemas/UpdateDepartmentRequest",
                            },
                        },
                    },
                },
                "responses": map[string]interface{}{
                    "200": map[string]interface{}{
                        "description": "Department updated successfully",
                        "content": map[string]interface{}{
                            "application/json": map[string]interface{}{
                                "schema": map[string]interface{}{
                                    "$ref": "#/components/schemas/DepartmentResponse",
                                },
                            },
                        },
                    },
                },
            },
            "delete": map[string]interface{}{
                "summary":     "Delete department",
                "description": "Delete a department by ID",
                "tags":        []string{"departments"},
                "security":    []interface{}{map[string]interface{}{"bearerAuth": []interface{}{}}},
                "parameters": []map[string]interface{}{
                    {"name": "id", "in": "path", "required": true, "schema": map[string]interface{}{"type": "string", "format": "uuid"}},
                },
                "responses": map[string]interface{}{
                    "200": map[string]interface{}{
                        "description": "Department deleted successfully",
                        "content": map[string]interface{}{
                            "application/json": map[string]interface{}{
                                "schema": map[string]interface{}{
                                    "$ref": "#/components/schemas/MessageResponse",
                                },
                            },
                        },
                    },
                },
            },
        },
	}

	// Add components/schemas
	components := map[string]interface{}{
        "schemas": map[string]interface{}{
            "CreateDepartmentRequest": map[string]interface{}{
                "type": "object",
                "required": []string{"name"},
                "properties": map[string]interface{}{
                    "name": map[string]interface{}{"type": "string"},
                    "description": map[string]interface{}{"type": "string"},
                    "resources": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
                },
            },
            "UpdateDepartmentRequest": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "name": map[string]interface{}{"type": "string"},
                    "description": map[string]interface{}{"type": "string"},
                    "resources": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
                },
            },
            "DepartmentResponse": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "data": map[string]interface{}{"$ref": "#/components/schemas/Department"},
                },
            },
            "DepartmentsResponse": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "data": map[string]interface{}{
                        "type": "array",
                        "items": map[string]interface{}{"$ref": "#/components/schemas/Department"},
                    },
                },
            },
			"LoginRequest": map[string]interface{}{
				"type": "object",
				"required": []string{"email", "password"},
				"properties": map[string]interface{}{
					"email": map[string]interface{}{
                        "type": "string",
                        "example": "admin@example.com",
					},
					"password": map[string]interface{}{
                        "type": "string",
                        "example": "admin123",
					},
				},
                "example": map[string]interface{}{
                    "email": "admin@example.com",
                    "password": "admin123",
                },
			},
			"RefreshTokenRequest": map[string]interface{}{
				"type": "object",
				"required": []string{"refresh_token"},
				"properties": map[string]interface{}{
					"refresh_token": map[string]interface{}{
                        "type": "string",
                        "example": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
					},
				},
			},
			"CreateUserRequest": map[string]interface{}{
				"type": "object",
				"required": []string{"email", "first_name", "last_name", "password", "role"},
				"properties": map[string]interface{}{
					"email": map[string]interface{}{
                        "type": "string",
                        "example": "john.doe@example.com",
					},
					"first_name": map[string]interface{}{
                        "type": "string",
                        "example": "John",
					},
					"last_name": map[string]interface{}{
                        "type": "string",
                        "example": "Doe",
					},
					"password": map[string]interface{}{
						"type":      "string",
						"minLength": 6,
                        "example":   "Passw0rd!",
					},
					"role": map[string]interface{}{
						"type": "string",
						"enum": []string{"admin", "employee"},
                        "example": "employee",
					},
				},
                "example": map[string]interface{}{
                    "email": "john.doe@example.com",
                    "first_name": "John",
                    "last_name": "Doe",
                    "password": "Passw0rd!",
                    "role": "employee",
                },
			},
			"UpdateUserRequest": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"email": map[string]interface{}{
                        "type": "string",
                        "example": "johnny.doe@example.com",
					},
					"first_name": map[string]interface{}{
                        "type": "string",
                        "example": "Johnny",
					},
					"last_name": map[string]interface{}{
                        "type": "string",
                        "example": "Doer",
					},
					"role": map[string]interface{}{
						"type": "string",
						"enum": []string{"admin", "employee"},
                        "example": "employee",
					},
				},
                "example": map[string]interface{}{
                    "email": "johnny.doe@example.com",
                    "first_name": "Johnny",
                    "last_name": "Doer",
                    "role": "employee",
                },
			},
			"ChangePasswordRequest": map[string]interface{}{
				"type": "object",
				"required": []string{"current_password", "new_password"},
				"properties": map[string]interface{}{
					"current_password": map[string]interface{}{
                        "type": "string",
                        "example": "OldPass@123",
					},
					"new_password": map[string]interface{}{
						"type":      "string",
						"minLength": 6,
                        "example":   "NewPass@123",
					},
				},
                "example": map[string]interface{}{
                    "current_password": "OldPass@123",
                    "new_password": "NewPass@123",
                },
			},
			"ResetPasswordRequest": map[string]interface{}{
				"type": "object",
				"required": []string{"email"},
				"properties": map[string]interface{}{
					"email": map[string]interface{}{
                        "type": "string",
                        "example": "john.doe@example.com",
					},
				},
                "example": map[string]interface{}{
                    "email": "john.doe@example.com",
                },
			},
			"ForgotPasswordRequest": map[string]interface{}{
				"type": "object",
				"required": []string{"email"},
				"properties": map[string]interface{}{
					"email": map[string]interface{}{
                        "type": "string",
                        "example": "john.doe@example.com",
					},
				},
                "example": map[string]interface{}{
                    "email": "john.doe@example.com",
                },
			},
			"UpdateStatusRequest": map[string]interface{}{
				"type": "object",
				"required": []string{"status"},
				"properties": map[string]interface{}{
					"status": map[string]interface{}{
						"type": "boolean",
					},
				},
			},
			"User": map[string]interface{}{
				"type": "object",
				"required": []string{"email", "first_name", "last_name"},
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type": "string",
						"format": "uuid",
						"description": "User UUID",
                        "example": "7a0a4aa5-3d0a-4c7e-9f2b-1234567890ab",
					},
					"email": map[string]interface{}{
                        "type": "string",
                        "example": "admin@example.com",
					},
					"first_name": map[string]interface{}{
                        "type": "string",
                        "example": "Admin",
					},
					"last_name": map[string]interface{}{
                        "type": "string",
                        "example": "User",
					},
					"role": map[string]interface{}{
						"type":        "string",
						"description": "admin, employee",
                        "example":     "admin",
					},
					"status": map[string]interface{}{
						"type":        "boolean",
						"description": "true = active, false = inactive",
						"default":     true,
					},
                    "departments": map[string]interface{}{
                        "type": "array",
                        "items": map[string]interface{}{
                            "$ref": "#/components/schemas/Department",
                        },
                        "description": "Departments the user belongs to",
                    },
					"created_at": map[string]interface{}{
                        "type": "string",
                        "example": "2025-01-01T10:00:00Z",
					},
					"updated_at": map[string]interface{}{
                        "type": "string",
                        "example": "2025-01-01T10:00:00Z",
					},
				},
                "example": map[string]interface{}{
                    "id": "7a0a4aa5-3d0a-4c7e-9f2b-1234567890ab",
                    "email": "admin@example.com",
                    "first_name": "Admin",
                    "last_name": "User",
                    "role": "admin",
                    "status": true,
                    "departments": []interface{}{
                        map[string]interface{}{"id": "b1a8a6f0-6f6a-4f3a-8f1f-111111111111", "name": "HR", "description": "Human Resources", "resources": []interface{}{"employees", "benefits"}},
                    },
                    "created_at": "2025-01-01T10:00:00Z",
                    "updated_at": "2025-01-01T10:00:00Z",
                },
			},
            "Department": map[string]interface{}{
                "type": "object",
                "properties": map[string]interface{}{
                    "id": map[string]interface{}{"type": "string", "format": "uuid", "example": "b1a8a6f0-6f6a-4f3a-8f1f-111111111111"},
                    "name": map[string]interface{}{"type": "string", "example": "HR"},
                    "description": map[string]interface{}{"type": "string", "example": "Human Resources"},
                    "resources": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "example": []interface{}{"employees", "benefits"}},
                    "created_at": map[string]interface{}{"type": "string", "example": "2025-01-01T10:00:00Z"},
                    "updated_at": map[string]interface{}{"type": "string", "example": "2025-01-01T10:00:00Z"},
                },
            },
			"AuthResponseData": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"access_token": map[string]interface{}{
						"type": "string",
					},
					"expires_in": map[string]interface{}{
						"type": "integer",
					},
					"refresh_token": map[string]interface{}{
						"type": "string",
					},
					"user": map[string]interface{}{
						"$ref": "#/components/schemas/User",
					},
				},
			},
			"AuthResponseWrapper": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"data": map[string]interface{}{
						"$ref": "#/components/schemas/AuthResponseData",
					},
				},
			},
			"UserResponse": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"data": map[string]interface{}{
						"$ref": "#/components/schemas/User",
					},
				},
			},
			"UsersResponse": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"data": map[string]interface{}{
						"type": "array",
						"items": map[string]interface{}{
							"$ref": "#/components/schemas/User",
						},
					},
				},
			},
			"MessageResponse": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"message": map[string]interface{}{
						"type":    "string",
						"example": "Operation completed successfully",
					},
					"success": map[string]interface{}{
						"type":    "boolean",
						"example": true,
					},
				},
			},
			"ErrorResponse": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"code": map[string]interface{}{
						"type":    "integer",
						"example": 400,
					},
					"error": map[string]interface{}{
						"type":    "string",
						"example": "Validation failed",
					},
					"message": map[string]interface{}{
						"type":    "string",
						"example": "Additional error details",
					},
				},
			},
		},
		"securitySchemes": map[string]interface{}{
			"bearerAuth": map[string]interface{}{
				"type":         "http",
				"scheme":       "bearer",
				"bearerFormat": "JWT",
				"description":  "JWT Bearer token authentication",
			},
			"cookieAuth": map[string]interface{}{
				"type":        "apiKey",
				"in":          "cookie",
				"name":        "session_token",
				"description": "Session cookie authentication",
			},
		},
	}

	// Merge paths and components into base spec
	merged := copyMap(g.baseSpec)
	merged["paths"] = paths
	merged["components"] = components

	return yaml.Marshal(merged)
}

func getBaseSpec(config SwaggerConfig) map[string]interface{} {
	servers := make([]interface{}, len(config.Servers))
	for i, server := range config.Servers {
		servers[i] = map[string]interface{}{
			"url":         server.URL,
			"description": server.Description,
		}
	}

	return map[string]interface{}{
		"openapi": "3.0.3",
		"info": map[string]interface{}{
			"title":       config.Title,
			"description": config.Description,
			"version":     config.Version,
		},
		"servers": servers,
	}
}

func copyMap(m map[string]interface{}) map[string]interface{} {
	copy := make(map[string]interface{})
	for k, v := range m {
		copy[k] = v
	}
	return copy
}

// ServeSwaggerUI serves embedded Swagger UI
func ServeSwaggerUI(specPath string) http.HandlerFunc {
	swaggerHTML := `<!DOCTYPE html>
<html>
<head>
    <title>Employee List API Documentation</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
        SwaggerUIBundle({
            url: '` + specPath + `',
            dom_id: '#swagger-ui',
            deepLinking: true,
            presets: [SwaggerUIBundle.presets.apis]
        })
    </script>
</body>
</html>`
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(swaggerHTML))
	}
}
