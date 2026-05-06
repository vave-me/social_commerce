#!/bin/bash

# Test script for all tickets service endpoints
BASE_URL="http://localhost:8080/api/tickets"
TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJ3d3cuZXhhbXBsZS5jb20iLCJleHAiOjE3NTUyNjA1MDIsImlhdCI6MTc1NTI1NjkwMiwiaXNzIjoidXNlcnNfc2VydmljZSIsImxhdCI6MCwibG9uZyI6MCwibmFtZSI6InN0cmluZyBzdHJpbmciLCJyb2xlIjoiYWRtaW4iLCJzdWIiOiJiZmZhMmIzOC02ZWM0LTQ1YzItYmI5Zi1lYWVhNjA2ZjIyOGUiLCJ1c2VybmFtZSI6InN0cmluZyJ9.kE1ESh9heY7wb-YjRfZw6JlkM5j1YoaHKT8mHS1LTSY"

echo "Testing Tickets Service Endpoints"
echo "================================="

# Match endpoints
echo -e "\n=== MATCH ENDPOINTS ==="

echo -e "\n1. Create Match"
curl -X POST "$BASE_URL/match" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "home_team_id": "team1",
    "away_team_id": "team2",
    "stadium_id": "stadium1",
    "match_date": "2025-02-01T15:00:00Z",
    "competition_type": "league",
    "competition_name": "Premier League"
  }' -w "\nStatus: %{http_code}\n"

echo -e "\n2. Get Match"
curl -X GET "$BASE_URL/match/match123" \
  -H "Authorization: Bearer $TOKEN" \
  -w "\nStatus: %{http_code}\n"

echo -e "\n3. List Matches"
curl -X GET "$BASE_URL/matches" \
  -H "Authorization: Bearer $TOKEN" \
  -w "\nStatus: %{http_code}\n"

echo -e "\n4. Update Match Date"
curl -X PUT "$BASE_URL/match/match123/date" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"new_date": "2025-02-02T15:00:00Z"}' \
  -w "\nStatus: %{http_code}\n"

echo -e "\n5. Cancel Match"
curl -X POST "$BASE_URL/match/match123/cancel" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"reason": "Weather conditions"}' \
  -w "\nStatus: %{http_code}\n"

echo -e "\n6. Postpone Match"
curl -X POST "$BASE_URL/match/match123/postpone" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"new_date": "2025-02-03T15:00:00Z", "reason": "Field maintenance"}' \
  -w "\nStatus: %{http_code}\n"

echo -e "\n7. Update Match Status"
curl -X PUT "$BASE_URL/match/match123/status" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "on_sale"}' \
  -w "\nStatus: %{http_code}\n"

echo -e "\n8. Set Dynamic Pricing"
curl -X POST "$BASE_URL/match/match123/dynamic-pricing" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"enabled": true, "base_prices": {"vip": 10000, "standard": 5000}}' \
  -w "\nStatus: %{http_code}\n"

echo -e "\n9. Publish Match"
curl -X POST "$BASE_URL/match/match123/publish" \
  -H "Authorization: Bearer $TOKEN" \
  -w "\nStatus: %{http_code}\n"

echo -e "\n10. Start Ticket Sales"
curl -X POST "$BASE_URL/match/match123/start-sales" \
  -H "Authorization: Bearer $TOKEN" \
  -w "\nStatus: %{http_code}\n"

echo -e "\n11. Update Attendance"
curl -X PUT "$BASE_URL/match/match123/attendance" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"attendance": 45000}' \
  -w "\nStatus: %{http_code}\n"

# Sector endpoints
echo -e "\n=== SECTOR ENDPOINTS ==="

echo -e "\n12. Add Sector"
curl -X POST "$BASE_URL/match/match123/sector" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "sector_id": "sector1",
    "name": "North Stand",
    "level": 1,
    "category": "standard",
    "total_seats": 5000,
    "base_price": 5000
  }' -w "\nStatus: %{http_code}\n"

echo -e "\n13. Add Row to Sector"
curl -X POST "$BASE_URL/match/match123/sector/sector1/row" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "row_id": "row1",
    "row_number": "A",
    "total_seats": 20
  }' -w "\nStatus: %{http_code}\n"

echo -e "\n14. Initialize Seats"
curl -X POST "$BASE_URL/match/match123/sector/sector1/row/row1/initialize-seats" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"start_number": 1, "end_number": 20}' \
  -w "\nStatus: %{http_code}\n"

echo -e "\n15. Update Sector Pricing"
curl -X PUT "$BASE_URL/match/match123/sector/sector1/pricing" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"new_price": 6000, "enable_dynamic_pricing": true}' \
  -w "\nStatus: %{http_code}\n"

# Ticket endpoints
echo -e "\n=== TICKET ENDPOINTS ==="

echo -e "\n16. Purchase Tickets"
curl -X POST "$BASE_URL/purchase" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "match_id": "match123",
    "seats": [
      {"sector_id": "sector1", "row_number": "A", "seat_number": 1}
    ],
    "payment_method": {"type": "card", "token": "tok_123"}
  }' -w "\nStatus: %{http_code}\n"

echo -e "\n17. Get Ticket"
curl -X GET "$BASE_URL/ticket/ticket123" \
  -H "Authorization: Bearer $TOKEN" \
  -w "\nStatus: %{http_code}\n"

echo -e "\n18. List My Tickets"
curl -X GET "$BASE_URL/my-tickets" \
  -H "Authorization: Bearer $TOKEN" \
  -w "\nStatus: %{http_code}\n"

echo -e "\n19. Transfer Ticket"
curl -X POST "$BASE_URL/ticket/ticket123/transfer" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "to_user_id": "user456",
    "to_user_name": "John Doe",
    "to_user_email": "redacted-email@example.com",
    "reason": "Gift"
  }' -w "\nStatus: %{http_code}\n"

echo -e "\n20. Validate Ticket"
curl -X POST "$BASE_URL/ticket/ticket123/validate" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"gate": "North Gate", "qr_code": "QR-ticket123-match123"}' \
  -w "\nStatus: %{http_code}\n"

echo -e "\n21. Use Ticket"
curl -X POST "$BASE_URL/ticket/ticket123/use" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"gate": "North Gate"}' \
  -w "\nStatus: %{http_code}\n"

echo -e "\n22. Cancel Ticket"
curl -X POST "$BASE_URL/ticket/ticket123/cancel" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"reason": "Cannot attend", "refund_amount": 5000}' \
  -w "\nStatus: %{http_code}\n"

# Stadium endpoints
echo -e "\n=== STADIUM ENDPOINTS ==="

echo -e "\n23. Get Stadium"
curl -X GET "$BASE_URL/stadium/stadium123" \
  -H "Authorization: Bearer $TOKEN" \
  -w "\nStatus: %{http_code}\n"

echo -e "\n24. List Stadiums"
curl -X GET "$BASE_URL/stadiums" \
  -H "Authorization: Bearer $TOKEN" \
  -w "\nStatus: %{http_code}\n"

echo -e "\n================================="
echo "Testing complete!"