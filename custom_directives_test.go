package jaal

import (
	"context"
	"testing"

	"go.appointy.com/jaal/graphql"
	"go.appointy.com/jaal/schemabuilder"
)

type TestUser struct {
	ID       string
	Name     string
	Email    string
	Password string
}

func TestCustomDirectives(t *testing.T) {
	// Create schema with custom directive
	sb := schemabuilder.NewSchema()

	// Register auth directive handler
	sb.RegisterDirective("auth", func(directiveName string, args interface{}, ctx interface{}) (bool, error) {
		dirCtx := ctx.(struct {
			FieldName  string
			ParentType string
			Context    context.Context
		})

		userID := dirCtx.Context.Value("userID")
		return userID != nil, nil
	})

	// Register private directive handler
	sb.RegisterDirective("private", func(directiveName string, args interface{}, ctx interface{}) (bool, error) {
		dirCtx := ctx.(struct {
			FieldName  string
			ParentType string
			Context    context.Context
		})

		userRole := dirCtx.Context.Value("userRole")
		return userRole != nil && userRole.(string) == "admin", nil
	})

	// Register test user object
	user := sb.Object("User", TestUser{})
	user.FieldFunc("id", func(ctx context.Context, u *TestUser) string {
		return u.ID
	})
	user.FieldFunc("name", func(ctx context.Context, u *TestUser) string {
		return u.Name
	})
	user.FieldFunc("email", func(ctx context.Context, u *TestUser) string {
		return u.Email
	})
	user.FieldFunc("password", func(ctx context.Context, u *TestUser) string {
		return u.Password
	})

	// Register query
	sb.Query().FieldFunc("user", func(ctx context.Context) *TestUser {
		return &TestUser{
			ID:       "1",
			Name:     "John Doe",
			Email:    "john@example.com",
			Password: "secret123",
		}
	})

	schema, err := sb.Build()
	if err != nil {
		t.Fatalf("Failed to build schema: %v", err)
	}

	testCases := []struct {
		name     string
		query    string
		context  context.Context
		expected map[string]interface{}
		hasError bool
	}{
		{
			name:  "Query without auth - should work for public fields",
			query: `{ user { id name email } }`,
			context: context.Background(),
			expected: map[string]interface{}{
				"user": map[string]interface{}{
					"id":    "1",
					"name":  "John Doe",
					"email": "john@example.com",
				},
			},
		},
		{
			name:     "Query with auth directive but no auth - should fail",
			query:    `{ user { id name email @auth } }`,
			context:  context.Background(),
			hasError: false, // Field should be excluded, but query should succeed
			expected: map[string]interface{}{
				"user": map[string]interface{}{
					"id":   "1",
					"name": "John Doe",
					// email should be missing
				},
			},
		},
		{
			name:  "Query with auth directive and auth - should work",
			query: `{ user { id name email @auth } }`,
			context: context.WithValue(context.Background(), "userID", "test-user"),
			expected: map[string]interface{}{
				"user": map[string]interface{}{
					"id":    "1",
					"name":  "John Doe",
					"email": "john@example.com",
				},
			},
		},
		{
			name:     "Query with private directive but no admin role - should exclude field",
			query:    `{ user { id name password @private } }`,
			context:  context.WithValue(context.Background(), "userRole", "user"),
			hasError: false,
			expected: map[string]interface{}{
				"user": map[string]interface{}{
					"id":   "1",
					"name": "John Doe",
					// password should be missing
				},
			},
		},
		{
			name:  "Query with private directive and admin role - should include field",
			query: `{ user { id name password @private } }`,
			context: context.WithValue(context.Background(), "userRole", "admin"),
			expected: map[string]interface{}{
				"user": map[string]interface{}{
					"id":       "1",
					"name":     "John Doe",
					"password": "secret123",
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			query, err := graphql.Parse(tc.query, nil)
			if err != nil {
				t.Fatalf("Failed to parse query: %v", err)
			}

			result, err := graphql.ExecuteWithSchema(tc.context, schema, schema.Query, nil, query)
			if tc.hasError && err == nil {
				t.Errorf("Expected error but got none")
				return
			}
			if !tc.hasError && err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if !tc.hasError {
				// Convert result to map for comparison
				resultMap, ok := result.(map[string]interface{})
				if !ok {
					t.Errorf("Expected result to be a map, got %T", result)
					return
				}

				// Check if expected fields are present and match
				userResult, ok := resultMap["user"].(map[string]interface{})
				if !ok {
					t.Errorf("Expected user field to be a map, got %T", resultMap["user"])
					return
				}

				expectedUser := tc.expected["user"].(map[string]interface{})
				for key, expectedValue := range expectedUser {
					if actualValue, exists := userResult[key]; !exists {
						t.Errorf("Expected field %s to be present", key)
					} else if actualValue != expectedValue {
						t.Errorf("Expected %s = %v, got %v", key, expectedValue, actualValue)
					}
				}

				// Check that unexpected fields are not present
				for key := range userResult {
					if _, expected := expectedUser[key]; !expected {
						t.Errorf("Unexpected field %s in result", key)
					}
				}
			}
		})
	}
}

func TestBuiltinDirectivesStillWork(t *testing.T) {
	sb := schemabuilder.NewSchema()

	// Register test user object
	user := sb.Object("User", TestUser{})
	user.FieldFunc("id", func(ctx context.Context, u *TestUser) string {
		return u.ID
	})
	user.FieldFunc("name", func(ctx context.Context, u *TestUser) string {
		return u.Name
	})

	// Register query
	sb.Query().FieldFunc("user", func(ctx context.Context) *TestUser {
		return &TestUser{
			ID:   "1",
			Name: "John Doe",
		}
	})

	schema, err := sb.Build()
	if err != nil {
		t.Fatalf("Failed to build schema: %v", err)
	}

	// Test @skip directive
	query, err := graphql.Parse(`{ user { id name @skip(if: true) } }`, nil)
	if err != nil {
		t.Fatalf("Failed to parse query: %v", err)
	}

	result, err := graphql.ExecuteWithSchema(context.Background(), schema, schema.Query, nil, query)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
		return
	}

	resultMap := result.(map[string]interface{})
	userResult := resultMap["user"].(map[string]interface{})

	if _, exists := userResult["name"]; exists {
		t.Errorf("Expected name field to be skipped due to @skip directive")
	}

	if userResult["id"] != "1" {
		t.Errorf("Expected id field to be present")
	}
}