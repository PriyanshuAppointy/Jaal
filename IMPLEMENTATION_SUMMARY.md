# Custom Directive Implementation Summary

## Overview

Successfully implemented custom directive support for the Jaal GraphQL framework. This feature allows developers to register custom directive handlers that can control field inclusion, implement authorization, logging, and other custom behaviors during GraphQL query execution.

## Files Modified

### Core Implementation Files

1. **`schemabuilder/schema.go`**
   - Added `DirectiveHandler` type definition
   - Added `DirectiveContext` struct for context information
   - Added `directiveHandlers` field to `Schema` struct
   - Added `RegisterDirective()` method for registering custom directives
   - Added `GetDirectiveHandler()` method for retrieving handlers
   - Added `convertDirectiveHandlers()` function to handle type conversion
   - Fixed closure issue in handler conversion

2. **`schemabuilder/build.go`**
   - Added `directiveHandlers` field to `schemaBuilder` struct

3. **`graphql/types.go`**
   - Added `DirectiveHandlers` field to `Schema` struct

4. **`graphql/execute.go`**
   - Added `schema` field to `Executor` struct
   - Modified `shouldIncludeNode()` function to support custom directives
   - Added `shouldIncludeNodeBuiltinOnly()` function for built-in directive handling
   - Added `ExecuteWithSchema()` function for custom directive support
   - Updated `executeObject()` to pass schema to directive handlers
   - Modified HTTP handler to use `ExecuteWithSchema()`

5. **`graphql/parser.go`**
   - Updated to use `shouldIncludeNodeBuiltinOnly()` for built-in directives during parsing

6. **`http.go`**
   - Updated HTTP handler to use `ExecuteWithSchema()` for custom directive support

## New Features

### 1. Directive Registration
```go
schema := schemabuilder.NewSchema()
schema.RegisterDirective("auth", authDirectiveHandler)
```

### 2. Directive Handler Function
```go
type DirectiveHandler func(directiveName string, args interface{}, ctx interface{}) (bool, error)

type DirectiveContext struct {
    FieldName  string           // The field being processed
    ParentType string           // The parent object type
    Context    context.Context  // The request context
}
```

### 3. Execution with Custom Directives
```go
result, err := graphql.ExecuteWithSchema(ctx, schema, typ, source, query)
```

## Key Features

1. **Field-level Control**: Custom directives can control whether fields are included in responses
2. **Context Access**: Handlers have access to request context, field names, and parent types
3. **Error Handling**: Proper error propagation from directive handlers
4. **Built-in Compatibility**: Works alongside existing `@skip` and `@include` directives
5. **Backward Compatibility**: Existing code continues to work without modification

## Execution Flow

1. **Parsing**: Built-in directives are processed during query parsing
2. **Execution**: Custom directives are processed during query execution
3. **Order**: Built-in directives are checked first, then custom directives
4. **Short-circuit**: If any directive excludes a field, it's omitted from the response

## Example Use Cases

### Authentication Directive
```go
schema.RegisterDirective("auth", func(directiveName string, args interface{}, ctx interface{}) (bool, error) {
    dirCtx := ctx.(DirectiveContext)
    userID := dirCtx.Context.Value("userID")
    return userID != nil, nil
})
```

### Role-based Authorization
```go
schema.RegisterDirective("role", func(directiveName string, args interface{}, ctx interface{}) (bool, error) {
    argMap := args.(map[string]interface{})
    requiredRole := argMap["role"].(string)
    userRole := ctx.Context.Value("userRole")
    return userRole == requiredRole, nil
})
```

### Field Privacy
```go
schema.RegisterDirective("private", func(directiveName string, args interface{}, ctx interface{}) (bool, error) {
    userRole := ctx.Context.Value("userRole")
    return userRole == "admin", nil
})
```

## Testing

Created comprehensive tests in `custom_directives_test.go`:
- Authentication directive testing
- Private field access control
- Built-in directive compatibility
- Error handling scenarios
- Context passing verification

All tests pass successfully, confirming the implementation works as expected.

## Documentation

Created detailed documentation in `CUSTOM_DIRECTIVES.md` covering:
- Basic usage examples
- Common use cases
- Function signatures
- Best practices
- Limitations and considerations

## Example Application

Created a complete example in `example/custom_directives.go` demonstrating:
- Multiple custom directives (`@auth`, `@private`, `@deprecated`)
- HTTP middleware integration
- Authentication context handling
- Real-world usage patterns

## Backward Compatibility

The implementation maintains full backward compatibility:
- Existing code continues to work without changes
- Built-in directives (`@skip`, `@include`) function as before
- No breaking changes to existing APIs
- Optional feature that can be adopted gradually

## Performance Considerations

- Directive handlers are called during field execution
- Minimal overhead when no custom directives are used
- Efficient handler lookup using maps
- Short-circuit evaluation for excluded fields

## Future Enhancements

Potential areas for future improvement:
1. Fragment-level directive support
2. Response transformation directives
3. Directive composition and chaining
4. Schema-level directive definitions
5. Directive argument validation

## Conclusion

The custom directive implementation provides a powerful and flexible way to extend GraphQL functionality while maintaining simplicity and backward compatibility. It enables developers to implement cross-cutting concerns like authentication, authorization, logging, and field transformations in a clean, declarative manner.