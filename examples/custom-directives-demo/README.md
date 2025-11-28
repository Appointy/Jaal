# Custom Directives Demo

This demo showcases Jaal's custom GraphQL directives feature with real-world examples.

## Features Demonstrated

✅ **4 Custom Directives:**
1. `@auth(role: String!)` - Role-based access control
2. `@cache(ttl: Int)` - Response caching with TTL
3. `@log` - Request logging and performance monitoring
4. `@rateLimit(max: Int)` - Rate limiting (requests per minute)

✅ **Multiple directives on single field**
✅ **Before and After resolver hooks**
✅ **Context modification**
✅ **Result transformation**
✅ **Error handling**

## Quick Start

```bash
# Run the server
cd examples/custom-directives-demo
go run main.go

# Server starts on http://localhost:9000
```

Visit http://localhost:9000 for documentation and example queries.

## Example Queries

### 1. Public Query (No Auth)
```bash
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ hello }"}'
```

**Response:**
```json
{"data":{"hello":"Welcome to Custom Directives Demo!"}}
```

---

### 2. Cached Query (60s TTL)
```bash
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ posts { id title content } }"}'
```

**First call:** 100ms delay (simulated slow query)
**Subsequent calls (within 60s):** Instant response from cache

**Server logs:**
```
[CACHE] ✗ Cache MISS for posts
[CACHE] ✓ Cached result for posts (TTL: 60s)
[CACHE] ✓ Cache HIT for posts  # subsequent calls
```

---

### 3. Admin-Only Query
```bash
# Without ADMIN role - FAILS
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ adminStats }"}'

# With ADMIN role - SUCCEEDS
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -H "X-User-Role: ADMIN" \
  -d '{"query": "{ adminStats }"}'
```

**Unauthorized response:**
```json
{"errors":[{"message":"forbidden: requires role 'ADMIN', have 'GUEST'"}]}
```

**Authorized response:**
```json
{
  "data": {
    "adminStats": {
      "totalPosts": 2,
      "totalUsers": 3,
      "timestamp": "2025-11-27T18:20:00Z"
    }
  }
}
```

---

### 4. Rate Limited Query
```bash
# Call this 4 times rapidly
for i in {1..4}; do
  curl -X POST http://localhost:9000/graphql \
    -H "Content-Type: application/json" \
    -d '{"query": "{ limitedResource }"}'
  echo ""
done
```

**First 3 calls:** Success
**4th call:** Rate limit error

**Response on 4th call:**
```json
{"errors":[{"message":"rate limit exceeded: max 3 requests per minute"}]}
```

---

### 5. Field-Level Auth (Email field requires ADMIN)
```bash
# USER role - email field filtered out
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -H "X-User-Role: USER" \
  -d '{"query": "{ users { id username email } }"}'

# ADMIN role - email field visible
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -H "X-User-Role: ADMIN" \
  -d '{"query": "{ users { id username email } }"}'
```

**USER response (email field fails):**
```json
{
  "data": {
    "users": [
      {
        "id": "1",
        "username": "admin",
        "email": null  # Forbidden
      }
    ]
  },
  "errors": [{"message": "forbidden: requires role 'ADMIN', have 'USER'"}]
}
```

**ADMIN response:**
```json
{
  "data": {
    "users": [
      {
        "id": "1",
        "username": "admin",
        "email": "admin@example.com"  # ✓ Allowed
      }
    ]
  }
}
```

---

### 6. Logged Query (Performance Monitoring)
```bash
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ users { id username } }"}'
```

**Server logs:**
```
[LOG] → Resolving field: users
[LOG] ← Resolved field: users (took 342µs)
```

---

### 7. Multiple Directives Chained
```bash
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -H "X-User-Role: ADMIN" \
  -d '{"query": "{ adminStats }"}'
```

**Directive execution order:**
```
@auth → @log → @cache → resolver → @cache → @log → @auth
```

**Server logs:**
```
[AUTH] ✓ User authorized with role: ADMIN
[LOG] → Resolving field: adminStats
[CACHE] ✗ Cache MISS for adminStats
[CACHE] ✓ Cached result for adminStats (TTL: 30s)
[LOG] ← Resolved field: adminStats (took 1.2ms)
```

---

## Available User Roles

Set via `X-User-Role` header:

- `ADMIN` - Full access to all fields and queries
- `USER` - Limited access (no admin endpoints, no email fields)
- `GUEST` - Public endpoints only (default if no header)

---

## GraphQL Introspection

Get full schema with directives:
```bash
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ __schema { directives { name description locations } } }"}'
```

---

## Code Structure

```
main.go
├── AuthDirective        - Role-based access control
├── CacheDirective       - In-memory caching with TTL
├── LogDirective         - Request logging & performance
├── RateLimitDirective   - Sliding window rate limiting
├── Server              - Data layer (users, posts)
└── main()              - Setup schema & HTTP server
```

Each directive implements the `DirectiveHandler` interface:
```go
type DirectiveHandler interface {
    BeforeResolve(ctx, info) (context.Context, error)
    AfterResolve(ctx, info, result) (interface{}, error)
}
```

---

## Testing the Demo

### Test Auth Directive
```bash
# Should fail (no role)
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ adminStats }"}'

# Should succeed
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -H "X-User-Role: ADMIN" \
  -d '{"query": "{ adminStats }"}'
```

### Test Cache Directive
```bash
# First call - slow (100ms)
time curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ posts { id title } }"}'

# Second call - instant (from cache)
time curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ posts { id title } }"}'
```

### Test Rate Limit Directive
```bash
# Run 4 times - 4th should fail
for i in {1..4}; do
  echo "Request $i:"
  curl -X POST http://localhost:9000/graphql \
    -H "Content-Type: application/json" \
    -d '{"query": "{ limitedResource }"}'
  echo -e "\n"
done
```

### Test Multiple Directives
```bash
# This query uses @auth + @log + @cache
curl -X POST http://localhost:9000/graphql \
  -H "Content-Type: application/json" \
  -H "X-User-Role: ADMIN" \
  -d '{"query": "{ adminStats }"}'

# Check server logs to see execution order
```

---

## Key Concepts

### Directive Execution Order
When multiple directives are chained:
```
@d1 @d2 @d3
```

**Execution flow:**
```
@d1.Before → @d2.Before → @d3.Before → Resolver → @d3.After → @d2.After → @d1.After
```

This creates a middleware "onion" pattern.

### Context Modification
Directives can add data to context:
```go
func (d *CacheDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    ctx = context.WithValue(ctx, "cache_hit", true)
    return ctx, nil
}
```

### Short-Circuit Execution
Returning error from `BeforeResolve` skips the resolver:
```go
func (d *AuthDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
    if !authorized {
        return ctx, errors.New("unauthorized")  // Resolver never runs
    }
    return ctx, nil
}
```

### Result Transformation
`AfterResolve` can modify the resolver result:
```go
func (d *CacheDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
    if cached := ctx.Value("cached_value"); cached != nil {
        return cached, nil  // Return cached value instead
    }
    return result, nil
}
```

---

## Production Considerations

This demo uses simplified implementations. For production:

1. **Auth Directive:** Verify JWT tokens, not headers
2. **Cache Directive:** Use Redis instead of in-memory map
3. **Rate Limit Directive:** Use distributed rate limiting (Redis)
4. **Log Directive:** Send to logging service (not stdout)

---

## Learn More

- [Custom Directives Documentation](../../docs/custom-directives.md)
- [Jaal README](../../README.md)
- [GraphQL Spec - Directives](https://spec.graphql.org/October2021/#sec-Type-System.Directives)
