# Custom Directive Support in Jaal

Jaal now supports custom GraphQL directives, allowing you to implement custom logic that can control field inclusion, add authorization, logging, transformations, and more.

## Overview

Custom directives in Jaal work by registering directive handlers that are called during query execution. Each directive handler can:

- Control whether a field should be included in the response
- Access the execution context (including the HTTP request context)
- Perform side effects like logging or metrics collection
- Access directive arguments

## Basic Usage

### 1. Register a Custom Directive Handler

```go
schema := schemabuilder.NewSchema()

// Register a custom directive handler
schema.RegisterDirective("auth", func(directiveName string, args interface{}, ctx schemabuilder.DirectiveContext) (bool, error) {
    // Check if user is authenticated
    userID := ctx.Context.Value("userID")
    if userID == nil {
        return false, fmt.Errorf("authentication required")
    }
    return true, nil
})
```

### 2. Use the Directive in GraphQL Queries

```graphql
query {
  user(id: "123") {
    id
    name
    email
    sensitiveData @auth
  }
}
```

## Directive Handler Function Signature

```go
type DirectiveHandler func(directiveName string, args interface{}, ctx DirectiveContext) (bool, error)

type DirectiveContext struct {
    FieldName  string           // The field being processed
    ParentType string           // The parent object type
    Context    context.Context  // The request context
}
```

**Parameters:**
- `directiveName`: The name of the directive being processed
- `args`: Arguments passed to the directive (as `map[string]interface{}`)
- `ctx`: Context information including field name, parent type, and request context

**Return Values:**
- `bool`: Whether the field should be included in the response
- `error`: Any error that occurred during processing

## Common Use Cases

### 1. Authentication Directive

```go
func authDirectiveHandler(directiveName string, args interface{}, ctx schemabuilder.DirectiveContext) (bool, error) {
    userID := ctx.Context.Value("userID")
    if userID == nil {
        return false, fmt.Errorf("authentication required for field %s", ctx.FieldName)
    }
    return true, nil
}

schema.RegisterDirective("auth", authDirectiveHandler)
```

Usage:
```graphql
query {
  user {
    id
    name
    privateData @auth
  }
}
```

### 2. Role-Based Authorization

```go
func roleDirectiveHandler(directiveName string, args interface{}, ctx schemabuilder.DirectiveContext) (bool, error) {
    argMap, ok := args.(map[string]interface{})
    if !ok {
        return false, fmt.Errorf("invalid arguments for @role directive")
    }
    
    requiredRole := argMap["role"].(string)
    userRole := ctx.Context.Value("userRole")
    
    if userRole == nil || userRole.(string) != requiredRole {
        return false, fmt.Errorf("insufficient permissions")
    }
    
    return true, nil
}

schema.RegisterDirective("role", roleDirectiveHandler)
```

Usage:
```graphql
query {
  user {
    id
    name
    adminOnlyData @role(role: "admin")
  }
}
```

### 3. Field Privacy

```go
func privateDirectiveHandler(directiveName string, args interface{}, ctx schemabuilder.DirectiveContext) (bool, error) {
    // Only show private fields to internal requests or admins
    isInternal := ctx.Context.Value("internal")
    userRole := ctx.Context.Value("userRole")
    
    return (isInternal != nil && isInternal.(bool)) || 
           (userRole != nil && userRole.(string) == "admin"), nil
}

schema.RegisterDirective("private", privateDirectiveHandler)
```

Usage:
```graphql
query {
  user {
    id
    name
    password @private
  }
}
```

### 4. Deprecation Warnings

```go
func deprecatedDirectiveHandler(directiveName string, args interface{}, ctx schemabuilder.DirectiveContext) (bool, error) {
    reason := "Field is deprecated"
    if argMap, ok := args.(map[string]interface{}); ok {
        if r, exists := argMap["reason"]; exists {
            reason = r.(string)
        }
    }
    
    log.Printf("DEPRECATION WARNING: Field %s.%s is deprecated: %s", 
        ctx.ParentType, ctx.FieldName, reason)
    
    return true, nil // Still include the field
}

schema.RegisterDirective("deprecated", deprecatedDirectiveHandler)
```

Usage:
```graphql
query {
  user {
    id
    oldName @deprecated(reason: "Use 'name' instead")
    name
  }
}
```

## Complete Example

```go
package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    
    "go.appointy.com/jaal"
    "go.appointy.com/jaal/schemabuilder"
)

func main() {
    schema := schemabuilder.NewSchema()
    
    // Register custom directives
    schema.RegisterDirective("auth", authDirective)
    schema.RegisterDirective("role", roleDirective)
    schema.RegisterDirective("private", privateDirective)
    
    // ... register your types and resolvers ...
    
    graphqlSchema, err := schema.Build()
    if err != nil {
        log.Fatal(err)
    }
    
    http.Handle("/graphql", jaal.HTTPHandler(graphqlSchema))
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

## Built-in Directives

Jaal continues to support the standard GraphQL built-in directives:

- `@skip(if: Boolean)`: Skip field if condition is true
- `@include(if: Boolean)`: Include field only if condition is true

Custom directives work alongside these built-in directives.

## Execution Order

1. Built-in directives (`@skip`, `@include`) are processed first
2. If built-in directives indicate the field should be excluded, custom directives are not called
3. Custom directives are processed in the order they appear on the field
4. If any custom directive returns `false`, the field is excluded from the response

## Error Handling

If a directive handler returns an error:
- The error is returned as part of the GraphQL response
- The field is excluded from the response
- Query execution continues for other fields

## Limitations

- Custom directives currently only work on field selections (not on fragments or inline fragments)
- Response transformation directives need to be implemented as post-processing steps
- Directive handlers should be stateless and thread-safe

## Testing

You can test your custom directives by creating GraphQL queries that use them and verifying the expected behavior:

```go
func TestAuthDirective(t *testing.T) {
    // Create schema with auth directive
    schema := schemabuilder.NewSchema()
    schema.RegisterDirective("auth", authDirectiveHandler)
    
    // ... setup test data and resolvers ...
    
    // Test authenticated request
    ctx := context.WithValue(context.Background(), "userID", "test-user")
    result, err := graphql.ExecuteWithSchema(ctx, schema, query, variables)
    
    // Assert expected results
}
```

## Best Practices

1. **Keep directive handlers simple and fast** - They run on every field evaluation
2. **Use meaningful error messages** - Help developers understand why fields are excluded
3. **Consider caching** - If your directive performs expensive operations, consider caching results
4. **Be consistent** - Use consistent naming and behavior across your directives
5. **Document your directives** - Provide clear documentation for custom directives in your API