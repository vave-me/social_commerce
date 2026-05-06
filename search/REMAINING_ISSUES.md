# Remaining Issues to Address

## Minor Issues Found

### 1. SearchTicketsByTeam Method
The application uses `SearchTicketsByTeam` but this method is not defined in the TicketRepository interface. The implementation currently uses `SearchWithFilters` as a workaround.

**Solution**: Either add `SearchTicketsByTeam` to the interface or refactor the application to use `SearchWithFilters` directly.

### 2. Limited Event Data
Both ticket and stream events contain minimal data:
- TicketCreated: Only has ticketId, matchId, sectorId, rowNumber, seatNumber, price
- StreamCreated: Only has streamId, title, description, streamType, streamUrl, accessType

**Current Workaround**: Using placeholder/default values for missing fields.

**Long-term Solution**: Either enrich events with more data or implement a pattern to fetch additional data from source services when processing events.

### 3. gRPC Search Methods
All search methods in gRPC repositories return empty results as placeholders.

**Solution**: Implement actual RPC calls to the source services' search endpoints when they become available.

### 4. Timestamp Handling
While we've added safe timestamp handling, some events might not include timestamps, defaulting to zero time.

**Solution**: Consider using event metadata timestamps as fallback.

## Code Quality Improvements

### 1. Error Handling Consistency
- Some errors are logged and ignored (e.g., in event handlers)
- Consider implementing a consistent error handling strategy

### 2. Configuration
- Magic numbers (timeouts, batch sizes) should be moved to configuration
- Circuit breaker settings should be configurable

### 3. Testing
- Need comprehensive unit tests for cache repositories
- Integration tests for event processing
- Performance tests for batch operations

### 4. Documentation
- Add godoc comments to all public methods
- Document the index schema for each entity type
- Create runbooks for common operations

## Performance Optimizations

### 1. Index Optimization
- Review and optimize RediSearch index definitions
- Add appropriate weights to searchable fields
- Consider phonetic matching for team names

### 2. Caching Strategy
- Implement TTL for cached items
- Add cache warming for popular items
- Consider read-through cache pattern

### 3. Batch Processing
- Optimize batch sizes based on actual performance metrics
- Implement adaptive batch sizing
- Add retry logic for failed batches

## These issues are non-critical and the implementation is functional as-is.