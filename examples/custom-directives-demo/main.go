package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"go.appointy.com/jaal"
	"go.appointy.com/jaal/introspection"
	"go.appointy.com/jaal/schemabuilder"
)

// ============================================================================
// 1. AUTH DIRECTIVE - Role-based access control
// ============================================================================

type AuthDirective struct{}

func (d *AuthDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
	args := info["args"].(map[string]interface{})
	requiredRole, ok := args["role"].(string)
	if !ok {
		return ctx, errors.New("auth directive requires 'role' argument")
	}

	// Get user role from context
	userRole := ctx.Value("userRole")
	if userRole == nil {
		return ctx, fmt.Errorf("unauthorized: authentication required")
	}

	if userRole.(string) != requiredRole {
		return ctx, fmt.Errorf("forbidden: requires role '%s', have '%s'", requiredRole, userRole)
	}

	log.Printf("[AUTH] ✓ User authorized with role: %s", requiredRole)
	return ctx, nil
}

func (d *AuthDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
	return result, nil
}

// ============================================================================
// 2. CACHE DIRECTIVE - Simple in-memory caching
// ============================================================================

type CacheDirective struct {
	cache map[string]cacheEntry
	mu    sync.RWMutex
}

type cacheEntry struct {
	value      interface{}
	expiration time.Time
}

func NewCacheDirective() *CacheDirective {
	return &CacheDirective{
		cache: make(map[string]cacheEntry),
	}
}

func (d *CacheDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
	args := info["args"].(map[string]interface{})
	ttl, ok := args["ttl"].(float64)
	if !ok {
		ttl = 60 // default 60 seconds
	}

	fieldName := info["fieldName"].(string)
	cacheKey := fmt.Sprintf("field:%s", fieldName)

	d.mu.RLock()
	entry, exists := d.cache[cacheKey]
	d.mu.RUnlock()

	if exists && time.Now().Before(entry.expiration) {
		log.Printf("[CACHE] ✓ Cache HIT for %s", fieldName)
		// Store cached value in context to skip resolver
		ctx = context.WithValue(ctx, "cached_value", entry.value)
		ctx = context.WithValue(ctx, "cache_hit", true)
	} else {
		log.Printf("[CACHE] ✗ Cache MISS for %s", fieldName)
		ctx = context.WithValue(ctx, "cache_ttl", int(ttl))
		ctx = context.WithValue(ctx, "cache_key", cacheKey)
	}

	return ctx, nil
}

func (d *CacheDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
	// Check if we used cache
	if cacheHit := ctx.Value("cache_hit"); cacheHit != nil && cacheHit.(bool) {
		cachedValue := ctx.Value("cached_value")
		return cachedValue, nil
	}

	// Store in cache
	if ttl := ctx.Value("cache_ttl"); ttl != nil {
		cacheKey := ctx.Value("cache_key").(string)
		d.mu.Lock()
		d.cache[cacheKey] = cacheEntry{
			value:      result,
			expiration: time.Now().Add(time.Duration(ttl.(int)) * time.Second),
		}
		d.mu.Unlock()
		log.Printf("[CACHE] ✓ Cached result for %s (TTL: %ds)", info["fieldName"], ttl)
	}

	return result, nil
}

// ============================================================================
// 3. LOG DIRECTIVE - Request logging and performance monitoring
// ============================================================================

type LogDirective struct{}

func (d *LogDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
	startTime := time.Now()
	ctx = context.WithValue(ctx, "log_start_time", startTime)

	fieldName := info["fieldName"].(string)
	log.Printf("[LOG] → Resolving field: %s", fieldName)

	return ctx, nil
}

func (d *LogDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
	startTime := ctx.Value("log_start_time").(time.Time)
	duration := time.Since(startTime)

	fieldName := info["fieldName"].(string)
	log.Printf("[LOG] ← Resolved field: %s (took %v)", fieldName, duration)

	return result, nil
}

// ============================================================================
// 4. RATE LIMIT DIRECTIVE - Simple rate limiting
// ============================================================================

type RateLimitDirective struct {
	requests map[string][]time.Time
	mu       sync.Mutex
}

func NewRateLimitDirective() *RateLimitDirective {
	return &RateLimitDirective{
		requests: make(map[string][]time.Time),
	}
}

func (d *RateLimitDirective) BeforeResolve(ctx context.Context, info map[string]interface{}) (context.Context, error) {
	args := info["args"].(map[string]interface{})
	maxRequests, ok := args["max"].(float64)
	if !ok {
		maxRequests = 10 // default 10 requests per minute
	}

	// Use field name as rate limit key (in production, use user ID)
	fieldName := info["fieldName"].(string)
	key := fmt.Sprintf("ratelimit:%s", fieldName)

	d.mu.Lock()
	defer d.mu.Unlock()

	// Clean up old requests (older than 1 minute)
	now := time.Now()
	cutoff := now.Add(-1 * time.Minute)

	times := d.requests[key]
	validTimes := []time.Time{}
	for _, t := range times {
		if t.After(cutoff) {
			validTimes = append(validTimes, t)
		}
	}

	// Check rate limit
	if len(validTimes) >= int(maxRequests) {
		return ctx, fmt.Errorf("rate limit exceeded: max %d requests per minute", int(maxRequests))
	}

	// Add this request
	validTimes = append(validTimes, now)
	d.requests[key] = validTimes

	log.Printf("[RATE LIMIT] ✓ Request %d/%d for %s", len(validTimes), int(maxRequests), fieldName)

	return ctx, nil
}

func (d *RateLimitDirective) AfterResolve(ctx context.Context, info map[string]interface{}, result interface{}) (interface{}, error) {
	return result, nil
}

// ============================================================================
// DATA MODELS
// ============================================================================

type User struct {
	ID       string
	Username string
	Email    string
	Role     string
}

type Post struct {
	ID      string
	Title   string
	Content string
	AuthorID string
}

type AdminStats struct {
	TotalUsers int
	TotalPosts int
	Timestamp  string
}

type Server struct {
	users map[string]*User
	posts map[string]*Post
}

func NewServer() *Server {
	return &Server{
		users: map[string]*User{
			"1": {ID: "1", Username: "admin", Email: "admin@example.com", Role: "ADMIN"},
			"2": {ID: "2", Username: "john", Email: "john@example.com", Role: "USER"},
			"3": {ID: "3", Username: "jane", Email: "jane@example.com", Role: "USER"},
		},
		posts: map[string]*Post{
			"101": {ID: "101", Title: "Hello World", Content: "First post!", AuthorID: "1"},
			"102": {ID: "102", Title: "GraphQL is awesome", Content: "Custom directives are great!", AuthorID: "2"},
		},
	}
}

// ============================================================================
// GRAPHQL SCHEMA SETUP
// ============================================================================

func (s *Server) SetupSchema() *schemabuilder.Schema {
	schema := schemabuilder.NewSchema()

	// Register directives
	schema.Directive("auth", &AuthDirective{}, []schemabuilder.DirectiveLocation{
		schemabuilder.DirectiveLocationField,
	})

	schema.Directive("cache", NewCacheDirective(), []schemabuilder.DirectiveLocation{
		schemabuilder.DirectiveLocationField,
	})

	schema.Directive("log", &LogDirective{}, []schemabuilder.DirectiveLocation{
		schemabuilder.DirectiveLocationField,
	})

	schema.Directive("rateLimit", NewRateLimitDirective(), []schemabuilder.DirectiveLocation{
		schemabuilder.DirectiveLocationField,
	})

	// Register AdminStats object
	adminStats := schema.Object("AdminStats", AdminStats{})
	adminStats.FieldFunc("totalUsers", func(s *AdminStats) int {
		return s.TotalUsers
	})
	adminStats.FieldFunc("totalPosts", func(s *AdminStats) int {
		return s.TotalPosts
	})
	adminStats.FieldFunc("timestamp", func(s *AdminStats) string {
		return s.Timestamp
	})

	// Register User object
	user := schema.Object("User", User{})
	user.FieldFunc("id", func(u *User) string {
		return u.ID
	})
	user.FieldFunc("username", func(u *User) string {
		return u.Username
	})

	// Email field with @auth directive - only ADMIN can see emails
	user.FieldFunc("email", func(u *User) string {
		return u.Email
	}).Directive("auth", map[string]interface{}{"role": "ADMIN"})

	user.FieldFunc("role", func(u *User) string {
		return u.Role
	})

	// Register Post object
	post := schema.Object("Post", Post{})
	post.FieldFunc("id", func(p *Post) string {
		return p.ID
	})
	post.FieldFunc("title", func(p *Post) string {
		return p.Title
	})
	post.FieldFunc("content", func(p *Post) string {
		return p.Content
	})

	// Query operations
	query := schema.Query()

	// Public endpoint - no directives
	query.FieldFunc("hello", func(ctx context.Context) string {
		return "Welcome to Custom Directives Demo!"
	})

	// Endpoint with @log directive
	query.FieldFunc("users", func(ctx context.Context) []*User {
		users := make([]*User, 0, len(s.users))
		for _, u := range s.users {
			users = append(users, u)
		}
		return users
	}).Directive("log", map[string]interface{}{})

	// Endpoint with @cache directive (60 second TTL)
	query.FieldFunc("posts", func(ctx context.Context) []*Post {
		time.Sleep(100 * time.Millisecond) // Simulate slow operation
		posts := make([]*Post, 0, len(s.posts))
		for _, p := range s.posts {
			posts = append(posts, p)
		}
		return posts
	}).Directive("cache", map[string]interface{}{"ttl": 60.0})

	// Endpoint with @rateLimit directive (3 requests per minute)
	query.FieldFunc("limitedResource", func(ctx context.Context) string {
		return "This endpoint is rate limited to 3 requests per minute"
	}).Directive("rateLimit", map[string]interface{}{"max": 3.0})

	// Endpoint with MULTIPLE directives chained
	query.FieldFunc("adminStats", func(ctx context.Context) *AdminStats {
		return &AdminStats{
			TotalUsers: len(s.users),
			TotalPosts: len(s.posts),
			Timestamp:  time.Now().Format(time.RFC3339),
		}
	}).Directive("auth", map[string]interface{}{"role": "ADMIN"}).
		Directive("log", map[string]interface{}{}).
		Directive("cache", map[string]interface{}{"ttl": 30.0})

	return schema
}

// ============================================================================
// HTTP MIDDLEWARE - Inject user role from header
// ============================================================================

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get role from header (in production, verify JWT token)
		role := r.Header.Get("X-User-Role")
		if role == "" {
			role = "GUEST" // default role
		}

		// Add role to context
		ctx := context.WithValue(r.Context(), "userRole", role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ============================================================================
// MAIN
// ============================================================================

func main() {
	server := NewServer()
	schema := server.SetupSchema()

	built, err := schema.Build()
	if err != nil {
		log.Fatal(err)
	}

	// Add introspection
	introspection.AddIntrospectionToSchema(built)

	// Setup HTTP handlers
	graphqlHandler := jaal.HTTPHandler(built)
	http.Handle("/graphql", authMiddleware(graphqlHandler))

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Documentation endpoint
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `
Custom Directives Demo Server
==============================

GraphQL Endpoint: POST /graphql

Available Directives:
---------------------
1. @auth(role: String!)     - Role-based access control
2. @cache(ttl: Int)          - Response caching with TTL
3. @log                      - Request logging
4. @rateLimit(max: Int)      - Rate limiting

Example Queries:
----------------

1. Public query (no auth needed):
   curl -X POST http://localhost:9000/graphql \
     -H "Content-Type: application/json" \
     -d '{"query": "{ hello }"}'

2. Get users (with logging):
   curl -X POST http://localhost:9000/graphql \
     -H "Content-Type: application/json" \
     -d '{"query": "{ users { id username } }"}'

3. Get posts (cached for 60s):
   curl -X POST http://localhost:9000/graphql \
     -H "Content-Type: application/json" \
     -d '{"query": "{ posts { id title } }"}'

4. Admin-only stats (requires ADMIN role):
   curl -X POST http://localhost:9000/graphql \
     -H "Content-Type: application/json" \
     -H "X-User-Role: ADMIN" \
     -d '{"query": "{ adminStats }"}'

5. Rate limited endpoint (max 3/min):
   curl -X POST http://localhost:9000/graphql \
     -H "Content-Type: application/json" \
     -d '{"query": "{ limitedResource }"}'

6. User email (ADMIN only - demonstrates @auth on field):
   curl -X POST http://localhost:9000/graphql \
     -H "Content-Type: application/json" \
     -H "X-User-Role: ADMIN" \
     -d '{"query": "{ users { id username email } }"}'

Available Roles:
----------------
- ADMIN   (full access)
- USER    (limited access)
- GUEST   (public only)

Set role via header: -H "X-User-Role: ADMIN"
`)
	})

	port := ":9000"
	log.Printf("🚀 Custom Directives Demo Server")
	log.Printf("📖 Documentation: http://localhost%s/", port)
	log.Printf("🔗 GraphQL Endpoint: http://localhost%s/graphql", port)
	log.Printf("💡 Try example queries from the docs!")
	log.Println()

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
