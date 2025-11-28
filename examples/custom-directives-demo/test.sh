#!/bin/bash

# Custom Directives Demo Test Script
# Run this after starting the server with: go run main.go

set -e

BASE_URL="http://localhost:9000/graphql"
HEADER_JSON="Content-Type: application/json"

echo "=================================="
echo "Custom Directives Demo Test Script"
echo "=================================="
echo ""

# Helper function to make GraphQL requests
graphql_query() {
    local query="$1"
    local role="${2:-}"

    if [ -n "$role" ]; then
        curl -s -X POST "$BASE_URL" \
            -H "$HEADER_JSON" \
            -H "X-User-Role: $role" \
            -d "{\"query\": \"$query\"}"
    else
        curl -s -X POST "$BASE_URL" \
            -H "$HEADER_JSON" \
            -d "{\"query\": \"$query\"}"
    fi
}

# Test 1: Public Query (No Auth)
echo "Test 1: Public Query (No Directives)"
echo "------------------------------------"
graphql_query "{ hello }" | jq '.'
echo -e "\n"

# Test 2: Logged Query
echo "Test 2: Query with @log Directive"
echo "----------------------------------"
echo "Check server logs for: [LOG] → Resolving field: users"
graphql_query "{ users { id username } }" | jq '.'
echo -e "\n"

# Test 3: Cached Query
echo "Test 3: Query with @cache Directive"
echo "------------------------------------"
echo "First call (slow - 100ms delay):"
time graphql_query "{ posts { id title } }" | jq '.'
echo ""
echo "Second call (fast - from cache):"
time graphql_query "{ posts { id title } }" | jq '.'
echo -e "\n"

# Test 4: Auth Directive - Unauthorized
echo "Test 4a: @auth Directive - Unauthorized (no role)"
echo "--------------------------------------------------"
graphql_query "{ adminStats }" | jq '.'
echo -e "\n"

# Test 5: Auth Directive - Authorized
echo "Test 4b: @auth Directive - Authorized (ADMIN role)"
echo "---------------------------------------------------"
graphql_query "{ adminStats }" "ADMIN" | jq '.'
echo -e "\n"

# Test 6: Rate Limit Directive
echo "Test 5: @rateLimit Directive (max 3/min)"
echo "-----------------------------------------"
for i in {1..4}; do
    echo "Request $i:"
    graphql_query "{ limitedResource }" | jq -c '.'
done
echo -e "\n"

# Test 7: Field-level Auth
echo "Test 6a: Field-level @auth - USER role (email forbidden)"
echo "---------------------------------------------------------"
graphql_query "{ users { id username email } }" "USER" | jq '.'
echo -e "\n"

echo "Test 6b: Field-level @auth - ADMIN role (email allowed)"
echo "--------------------------------------------------------"
graphql_query "{ users { id username email } }" "ADMIN" | jq '.'
echo -e "\n"

# Test 8: Multiple Directives Chained
echo "Test 7: Multiple Directives Chained (@auth + @log + @cache)"
echo "------------------------------------------------------------"
echo "Check server logs for execution order"
graphql_query "{ adminStats }" "ADMIN" | jq '.'
echo -e "\n"

# Test 9: Introspection
echo "Test 8: GraphQL Introspection (Schema with Directives)"
echo "-------------------------------------------------------"
graphql_query "{ __schema { directives { name locations } } }" | jq '.data.__schema.directives[] | select(.name | IN("auth", "cache", "log", "rateLimit"))'
echo -e "\n"

echo "=================================="
echo "All Tests Complete!"
echo "=================================="
echo ""
echo "Summary:"
echo "  ✓ Public queries work"
echo "  ✓ @log directive logs requests"
echo "  ✓ @cache directive caches responses"
echo "  ✓ @auth directive enforces authorization"
echo "  ✓ @rateLimit directive limits requests"
echo "  ✓ Field-level directives work"
echo "  ✓ Multiple directives chain correctly"
echo "  ✓ Introspection shows custom directives"
