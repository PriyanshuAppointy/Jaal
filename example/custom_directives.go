package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"go.appointy.com/jaal"
	"go.appointy.com/jaal/introspection"
	"go.appointy.com/jaal/schemabuilder"
)

type Server struct {
	Users []*User
}

type User struct {
	ID       string
	Name     string
	Email    string
	IsAdmin  bool
	Password string // This will be hidden with @private directive
}

type CreateUserRequest struct {
	Name  string
	Email string
}

// Custom directive handlers
func authDirectiveHandler(directiveName string, args interface{}, ctx interface{}) (bool, error) {
	// Extract context
	dirCtx := ctx.(struct {
		FieldName  string
		ParentType string
		Context    context.Context
	})

	// Check if user is authenticated (in a real app, you'd check JWT tokens, etc.)
	userID := dirCtx.Context.Value("userID")
	if userID == nil {
		return false, fmt.Errorf("authentication required for field %s", dirCtx.FieldName)
	}

	// Parse directive arguments
	argMap, ok := args.(map[string]interface{})
	if !ok {
		return true, nil // No specific role requirement
	}

	requiredRole, exists := argMap["role"]
	if !exists {
		return true, nil // No role requirement
	}

	// In a real app, you'd fetch user roles from the database
	userRole := dirCtx.Context.Value("userRole")
	if userRole == nil || userRole != requiredRole {
		return false, fmt.Errorf("insufficient permissions for field %s", dirCtx.FieldName)
	}

	return true, nil
}

func privateDirectiveHandler(directiveName string, args interface{}, ctx interface{}) (bool, error) {
	// Extract context
	dirCtx := ctx.(struct {
		FieldName  string
		ParentType string
		Context    context.Context
	})

	// Check if the request is internal or from an admin user
	isInternal := dirCtx.Context.Value("internal")
	userRole := dirCtx.Context.Value("userRole")

	if isInternal != nil && isInternal.(bool) {
		return true, nil
	}

	if userRole != nil && userRole.(string) == "admin" {
		return true, nil
	}

	// Hide private fields from regular users
	return false, nil
}

func deprecatedDirectiveHandler(directiveName string, args interface{}, ctx interface{}) (bool, error) {
	// Extract context
	dirCtx := ctx.(struct {
		FieldName  string
		ParentType string
		Context    context.Context
	})

	// Log deprecation warning
	reason := "Field is deprecated"
	if argMap, ok := args.(map[string]interface{}); ok {
		if r, exists := argMap["reason"]; exists {
			reason = r.(string)
		}
	}

	log.Printf("DEPRECATION WARNING: Field %s.%s is deprecated: %s", 
		dirCtx.ParentType, dirCtx.FieldName, reason)

	// Still include the field
	return true, nil
}

func uppercaseDirectiveHandler(directiveName string, args interface{}, ctx interface{}) (bool, error) {
	// This directive would modify the response, but for simplicity we just include the field
	// In a real implementation, you might need to modify the response in a post-processing step
	return true, nil
}

func RegisterPayload(schema *schemabuilder.Schema) {
	user := schema.Object("User", User{})
	user.FieldFunc("id", func(ctx context.Context, in *User) *schemabuilder.ID {
		return &schemabuilder.ID{Value: in.ID}
	})
	user.FieldFunc("name", func(ctx context.Context, in *User) string {
		return in.Name
	})
	user.FieldFunc("email", func(ctx context.Context, in *User) string {
		return in.Email
	})
	user.FieldFunc("isAdmin", func(ctx context.Context, in *User) bool {
		return in.IsAdmin
	})
	user.FieldFunc("password", func(ctx context.Context, in *User) string {
		return in.Password
	})
}

func RegisterInput(schema *schemabuilder.Schema) {
	input := schema.InputObject("CreateUserRequest", CreateUserRequest{})
	input.FieldFunc("name", func(target *CreateUserRequest, source string) {
		target.Name = source
	})
	input.FieldFunc("email", func(target *CreateUserRequest, source string) {
		target.Email = source
	})
}

func (s *Server) RegisterOperations(schema *schemabuilder.Schema) {
	schema.Query().FieldFunc("user", func(ctx context.Context, args struct {
		ID *schemabuilder.ID
	}) *User {
		for _, user := range s.Users {
			if user.ID == args.ID.Value {
				return user
			}
		}
		return nil
	})

	schema.Query().FieldFunc("users", func(ctx context.Context) []*User {
		return s.Users
	})

	schema.Mutation().FieldFunc("createUser", func(ctx context.Context, args struct {
		Input *CreateUserRequest
	}) *User {
		user := &User{
			ID:       uuid.Must(uuid.NewUUID()).String(),
			Name:     args.Input.Name,
			Email:    args.Input.Email,
			IsAdmin:  false,
			Password: "secret123", // In real app, this would be hashed
		}
		s.Users = append(s.Users, user)
		return user
	})
}

// Middleware to add authentication context
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		
		// Simple auth simulation - in real app you'd validate JWT tokens
		authHeader := r.Header.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimPrefix(authHeader, "Bearer ")
			
			// Simulate different users
			switch token {
			case "admin-token":
				ctx = context.WithValue(ctx, "userID", "admin")
				ctx = context.WithValue(ctx, "userRole", "admin")
			case "user-token":
				ctx = context.WithValue(ctx, "userID", "user")
				ctx = context.WithValue(ctx, "userRole", "user")
			case "internal-token":
				ctx = context.WithValue(ctx, "internal", true)
			}
		}
		
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func main() {
	sb := schemabuilder.NewSchema()
	
	// Register custom directive handlers
	sb.RegisterDirective("auth", authDirectiveHandler)
	sb.RegisterDirective("private", privateDirectiveHandler)
	sb.RegisterDirective("deprecated", deprecatedDirectiveHandler)
	sb.RegisterDirective("uppercase", uppercaseDirectiveHandler)
	
	RegisterPayload(sb)
	RegisterInput(sb)

	s := &Server{
		Users: []*User{
			{
				ID:       "1",
				Name:     "John Doe",
				Email:    "john@example.com",
				IsAdmin:  false,
				Password: "secret123",
			},
			{
				ID:       "2",
				Name:     "Jane Admin",
				Email:    "jane@example.com",
				IsAdmin:  true,
				Password: "admin456",
			},
		},
	}

	s.RegisterOperations(sb)
	schema, err := sb.Build()
	if err != nil {
		log.Fatalln(err)
	}

	introspection.AddIntrospectionToSchema(schema)

	// Create handler with authentication middleware
	handler := authMiddleware(jaal.HTTPHandler(schema))
	http.Handle("/graphql", handler)
	
	log.Println("Server running on :9000")
	log.Println("Try these GraphQL queries:")
	log.Println()
	log.Println("1. Query without auth (should work for public fields):")
	log.Println(`curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ users { id name email } }"}'`)
	log.Println()
	log.Println("2. Query with admin auth (should show all fields including private):")
	log.Println(`curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer admin-token" \
  -d '{"query": "{ users { id name email password @private isAdmin @auth(role: \"admin\") } }"}'`)
	log.Println()
	log.Println("3. Query with user auth (should hide private fields):")
	log.Println(`curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer user-token" \
  -d '{"query": "{ users { id name email password @private } }"}'`)
	log.Println()
	log.Println("4. Query with deprecated field (should show warning in logs):")
	log.Println(`curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ users { id name @deprecated(reason: \"Use fullName instead\") } }"}'`)

	if err := http.ListenAndServe(":9000", nil); err != nil {
		panic(err)
	}
}