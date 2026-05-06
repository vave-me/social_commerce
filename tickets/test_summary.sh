#!/bin/bash

# Summary test script for tickets service endpoints
BASE_URL="http://localhost:8080/api/tickets"
TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJ3d3cuZXhhbXBsZS5jb20iLCJleHAiOjE3NTUyNjA1MDIsImlhdCI6MTc1NTI1NjkwMiwiaXNzIjoidXNlcnNfc2VydmljZSIsImxhdCI6MCwibG9uZyI6MCwibmFtZSI6InN0cmluZyBzdHJpbmciLCJyb2xlIjoiYWRtaW4iLCJzdWIiOiJiZmZhMmIzOC02ZWM0LTQ1YzItYmI5Zi1lYWVhNjA2ZjIyOGUiLCJ1c2VybmFtZSI6InN0cmluZyJ9.kE1ESh9heY7wb-YjRfZw6JlkM5j1YoaHKT8mHS1LTSY"

echo "==================================="
echo "Tickets Service Endpoint Summary"
echo "==================================="
echo ""

# Array to store results
declare -A results

# Function to test endpoint
test_endpoint() {
    local name=$1
    local method=$2
    local url=$3
    local data=$4
    
    if [ -z "$data" ]; then
        response=$(curl -s -X $method "$BASE_URL$url" \
            -H "Authorization: Bearer $TOKEN" \
            -w "\n%{http_code}")
    else
        response=$(curl -s -X $method "$BASE_URL$url" \
            -H "Authorization: Bearer $TOKEN" \
            -H "Content-Type: application/json" \
            -d "$data" \
            -w "\n%{http_code}")
    fi
    
    http_code=$(echo "$response" | tail -n1)
    results["$name"]="$http_code"
}

# Test all endpoints
test_endpoint "Create Match" "POST" "/match" '{"home_team_id":"team1","away_team_id":"team2","stadium_id":"stadium1","match_date":"2025-02-01T15:00:00Z","competition_type":"league","competition_name":"Premier League"}'
test_endpoint "Get Match" "GET" "/match/match123" ""
test_endpoint "List Matches" "GET" "/matches" ""
test_endpoint "Update Match Date" "PUT" "/match/match123/date" '{"new_date":"2025-02-02T15:00:00Z"}'
test_endpoint "Cancel Match" "POST" "/match/match123/cancel" '{"reason":"Weather"}'
test_endpoint "Postpone Match" "POST" "/match/match123/postpone" '{"new_date":"2025-02-03T15:00:00Z","reason":"Field maintenance"}'
test_endpoint "Update Match Status" "PUT" "/match/match123/status" '{"status":"on_sale"}'
test_endpoint "Set Dynamic Pricing" "POST" "/match/match123/dynamic-pricing" '{"enabled":true,"base_prices":{"vip":10000,"standard":5000}}'
test_endpoint "Publish Match" "POST" "/match/match123/publish" ""
test_endpoint "Start Ticket Sales" "POST" "/match/match123/start-sales" ""
test_endpoint "Update Attendance" "PUT" "/match/match123/attendance" '{"attendance":45000}'
test_endpoint "Add Sector" "POST" "/match/match123/sector" '{"sector_id":"sector1","name":"North Stand","level":1,"category":"standard","total_seats":5000,"base_price":5000}'
test_endpoint "Add Row to Sector" "POST" "/match/match123/sector/sector1/row" '{"row_id":"row1","row_number":"A","total_seats":20}'
test_endpoint "Initialize Seats" "POST" "/match/match123/sector/sector1/row/row1/initialize-seats" '{"start_number":1,"end_number":20}'
test_endpoint "Update Sector Pricing" "PUT" "/match/match123/sector/sector1/pricing" '{"new_price":6000,"enable_dynamic_pricing":true}'
test_endpoint "Purchase Tickets" "POST" "/purchase" '{"match_id":"match123","seats":[{"sector_id":"sector1","row_number":"A","seat_number":1}],"payment_method":{"type":"card","token":"tok_123"}}'
test_endpoint "Get Ticket" "GET" "/ticket/ticket123" ""
test_endpoint "List My Tickets" "GET" "/my-tickets" ""
test_endpoint "Transfer Ticket" "POST" "/ticket/ticket123/transfer" '{"to_user_id":"user456","to_user_name":"John Doe","to_user_email":"redacted-email@example.com","reason":"Gift"}'
test_endpoint "Validate Ticket" "POST" "/ticket/ticket123/validate" '{"gate":"North Gate","qr_code":"QR-ticket123-match123"}'
test_endpoint "Use Ticket" "POST" "/ticket/ticket123/use" '{"gate":"North Gate"}'
test_endpoint "Cancel Ticket" "POST" "/ticket/ticket123/cancel" '{"reason":"Cannot attend","refund_amount":5000}'
test_endpoint "Get Stadium" "GET" "/stadium/stadium123" ""
test_endpoint "List Stadiums" "GET" "/stadiums" ""

# Print summary
echo "Endpoint | Status Code"
echo "---------|------------"
for endpoint in "${!results[@]}"; do
    status="${results[$endpoint]}"
    color=""
    if [ "$status" = "200" ] || [ "$status" = "201" ]; then
        color="\033[32m"  # Green for success
    elif [ "$status" = "404" ] || [ "$status" = "501" ]; then
        color="\033[33m"  # Yellow for not found/not implemented
    elif [ "$status" = "400" ] || [ "$status" = "401" ] || [ "$status" = "403" ]; then
        color="\033[31m"  # Red for client errors
    elif [ "$status" = "500" ] || [ "$status" = "502" ] || [ "$status" = "503" ]; then
        color="\033[35m"  # Magenta for server errors
    fi
    printf "%-30s | ${color}%s\033[0m\n" "$endpoint" "$status"
done

echo ""
echo "==================================="
echo "Summary Statistics:"
echo "==================================="

# Count status codes
success=0
client_error=0
server_error=0
not_found=0

for status in "${results[@]}"; do
    if [ "$status" = "200" ] || [ "$status" = "201" ]; then
        ((success++))
    elif [ "$status" = "404" ] || [ "$status" = "501" ]; then
        ((not_found++))
    elif [[ "$status" =~ ^4 ]]; then
        ((client_error++))
    elif [[ "$status" =~ ^5 ]]; then
        ((server_error++))
    fi
done

total=${#results[@]}
echo "Total Endpoints Tested: $total"
echo "Successful (2xx): $success"
echo "Client Errors (4xx): $client_error"
echo "Not Found/Not Implemented: $not_found"
echo "Server Errors (5xx): $server_error"
echo ""

# Check for panics in logs
echo "Checking for recent panics..."
panic_count=$(docker logs tickets 2>&1 | tail -100 | grep -c "panic:" || true)
if [ "$panic_count" -eq 0 ]; then
    echo "✓ No panics detected in recent logs"
else
    echo "✗ Found $panic_count panic(s) in recent logs"
fi