#!/bin/bash

# Test script for tickets service endpoints
# Using the provided access token

TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiJ3d3cuZXhhbXBsZS5jb20iLCJleHAiOjE3NTUyNTcxMjMsImlhdCI6MTc1NTI1MzUyMywiaXNzIjoidXNlcnNfc2VydmljZSIsImxhdCI6MCwibG9uZyI6MCwibmFtZSI6InN0cmluZyBzdHJpbmciLCJyb2xlIjoiYWRtaW4iLCJzdWIiOiJiZmZhMmIzOC02ZWM0LTQ1YzItYmI5Zi1lYWVhNjA2ZjIyOGUiLCJ1c2VybmFtZSI6InN0cmluZyJ9.chf1NVedTTWC3Y8IPHixqB8Pq0HDjjWN1c_OUgH3Dd0"
BASE_URL="http://localhost:8080/api/tickets"
USER_ID="bffa2b38-6ec4-45c2-bb9f-eaea606f228e"

echo "============================================"
echo "Testing Tickets Service Endpoints"
echo "============================================"

# Test GetUpcomingMatches
echo -e "\n1. Testing GetUpcomingMatches"
curl -X GET "$BASE_URL/matches/upcoming?page=1&page_size=10" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\n"

# Test GetUserTickets
echo -e "\n2. Testing GetUserTickets"
curl -X GET "$BASE_URL/user/$USER_ID/tickets?include_past=true&page=1&page_size=10" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\n"

# Test GetUserUpcomingMatches
echo -e "\n3. Testing GetUserUpcomingMatches"
curl -X GET "$BASE_URL/user/$USER_ID/matches" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\n"

# Test SearchMatches
echo -e "\n4. Testing SearchMatches"
curl -X GET "$BASE_URL/matches/search?query=Real%20Madrid" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\n"

# Test GetMatch with a sample ID
echo -e "\n5. Testing GetMatch"
curl -X GET "$BASE_URL/match/match123" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\n"

# Test GetTicket with a sample ID
echo -e "\n6. Testing GetTicket"
curl -X GET "$BASE_URL/ticket/ticket123?include_qr_code=true" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\n"

# Test GetStadium with a sample ID
echo -e "\n7. Testing GetStadium"
curl -X GET "$BASE_URL/stadium/stadium123" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\n"

# Test GetSectorAvailability
echo -e "\n8. Testing GetSectorAvailability"
curl -X GET "$BASE_URL/match/match123/sector/sector123/availability" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\n"

# Test ValidateTicket
echo -e "\n9. Testing ValidateTicket"
curl -X POST "$BASE_URL/validate" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "qr_code": "test_qr_code",
    "gate_number": "A1",
    "validator_id": "validator123"
  }' \
  -w "\nStatus: %{http_code}\n"

# Test CreateMatch (POST)
echo -e "\n10. Testing CreateMatch"
curl -X POST "$BASE_URL/matches" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "home_team_id": "team1",
    "away_team_id": "team2",
    "stadium_id": "stadium123",
    "match_date": "2025-02-01T15:00:00Z",
    "competition_type": 1,
    "competition_name": "Test League",
    "round": 10,
    "season": "2024/2025",
    "sector_pricing": [
      {
        "sector_id": "sector1",
        "base_price": 5000,
        "dynamic_pricing": false
      }
    ]
  }' \
  -w "\nStatus: %{http_code}\n"

# Test PurchaseTickets
echo -e "\n11. Testing PurchaseTickets"
curl -X POST "$BASE_URL/purchase" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "match_id": "match123",
    "user_id": "'$USER_ID'",
    "seats": [
      {
        "sector_id": "sector1",
        "row": "A",
        "seat_number": 10
      }
    ],
    "payment_method": 1
  }' \
  -w "\nStatus: %{http_code}\n"

# Test ReserveTickets
echo -e "\n12. Testing ReserveTickets"
curl -X POST "$BASE_URL/reserve" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "match_id": "match123",
    "user_id": "'$USER_ID'",
    "seats": [
      {
        "sector_id": "sector1",
        "row": "B",
        "seat_number": 15
      }
    ],
    "reservation_duration_minutes": 10
  }' \
  -w "\nStatus: %{http_code}\n"

# Test TransferTicket
echo -e "\n13. Testing TransferTicket"
curl -X POST "$BASE_URL/ticket/ticket123/transfer" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "from_user_id": "'$USER_ID'",
    "to_user_id": "user456",
    "to_email": "redacted-email@example.com",
    "reason": "Gift"
  }' \
  -w "\nStatus: %{http_code}\n"

# Test CancelTicket
echo -e "\n14. Testing CancelTicket"
curl -X POST "$BASE_URL/ticket/ticket123/cancel" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "reason": "Cannot attend"
  }' \
  -w "\nStatus: %{http_code}\n"

# Test RefundTicket
echo -e "\n15. Testing RefundTicket"
curl -X POST "$BASE_URL/ticket/ticket123/refund" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "refund_amount": 5000,
    "reason": "Match cancelled"
  }' \
  -w "\nStatus: %{http_code}\n"

# Test CreateSeasonTicket
echo -e "\n16. Testing CreateSeasonTicket"
curl -X POST "$BASE_URL/season-tickets" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "'$USER_ID'",
    "team_id": "team1",
    "sector_id": "sector1",
    "row_number": "A",
    "seat_number": 1,
    "season": "2024/2025",
    "included_competitions": ["league", "cup"],
    "price": 50000
  }' \
  -w "\nStatus: %{http_code}\n"

# Test RenewSeasonTicket
echo -e "\n17. Testing RenewSeasonTicket"
curl -X POST "$BASE_URL/season-ticket/st123/renew" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "new_season": "2025/2026",
    "payment_method": 1
  }' \
  -w "\nStatus: %{http_code}\n"

# Test CreateStadium
echo -e "\n18. Testing CreateStadium"
curl -X POST "$BASE_URL/stadiums" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Stadium",
    "city": "Madrid",
    "country": "Spain",
    "capacity": 50000,
    "location": {
      "latitude": 40.4168,
      "longitude": -3.7038
    },
    "sections": [
      {
        "name": "North Stand",
        "type": 1,
        "capacity": 10000,
        "rows": [
          {
            "number": "A",
            "seat_count": 50
          }
        ]
      }
    ],
    "image_url": "http://example.com/stadium.jpg",
    "facilities": ["parking", "vip_lounge"]
  }' \
  -w "\nStatus: %{http_code}\n"

# Test UpdateMatch
echo -e "\n19. Testing UpdateMatch"
curl -X PUT "$BASE_URL/match/match123" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "match_date": "2025-02-02T17:00:00Z",
    "referee": "John Smith",
    "officials": ["Assistant 1", "Assistant 2"]
  }' \
  -w "\nStatus: %{http_code}\n"

# Test OpenMatchSales
echo -e "\n20. Testing OpenMatchSales"
curl -X POST "$BASE_URL/match/match123/open-sales" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "sales_start_at": "2025-01-15T10:00:00Z",
    "sales_end_at": "2025-02-01T14:00:00Z"
  }' \
  -w "\nStatus: %{http_code}\n"

# Test CloseMatchSales
echo -e "\n21. Testing CloseMatchSales"
curl -X POST "$BASE_URL/match/match123/close-sales" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -w "\nStatus: %{http_code}\n"

# Test CancelMatch
echo -e "\n22. Testing CancelMatch"
curl -X POST "$BASE_URL/match/match123/cancel" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "reason": "Bad weather",
    "issue_refunds": true
  }' \
  -w "\nStatus: %{http_code}\n"

# Test PostponeMatch
echo -e "\n23. Testing PostponeMatch"
curl -X POST "$BASE_URL/match/match123/postpone" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "new_date": "2025-02-10T15:00:00Z",
    "reason": "Stadium maintenance"
  }' \
  -w "\nStatus: %{http_code}\n"

# Test UpdateSectorPricing
echo -e "\n24. Testing UpdateSectorPricing"
curl -X PUT "$BASE_URL/match/match123/sector/sector1/pricing" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "new_price": 7500,
    "enable_dynamic_pricing": true
  }' \
  -w "\nStatus: %{http_code}\n"

echo -e "\n============================================"
echo "Test completed"
echo "============================================"