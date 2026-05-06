# API Documentation

## API Overview
Our RESTful and GraphQL APIs provide complete programmatic access to all platform features. Built with developers in mind, our APIs are well-documented, versioned, and designed for high performance at scale.

## Getting Started

### Base URLs
```
Production: https://api.platform.com/v2
Staging: https://api-staging.platform.com/v2
Sandbox: https://sandbox.platform.com/v2
GraphQL: https://graphql.platform.com/v1
WebSocket: wss://realtime.platform.com
```

### Authentication
All API requests require authentication using OAuth 2.0 or API keys.

#### OAuth 2.0 Flow
```javascript
// 1. Request authorization
GET /oauth/authorize?
  client_id=YOUR_CLIENT_ID&
  redirect_uri=YOUR_REDIRECT_URI&
  response_type=code&
  scope=read write

// 2. Exchange code for token
POST /oauth/token
{
  "grant_type": "authorization_code",
  "code": "AUTH_CODE",
  "client_id": "YOUR_CLIENT_ID",
  "client_secret": "YOUR_CLIENT_SECRET"
}

// 3. Use access token
Authorization: Bearer YOUR_ACCESS_TOKEN
```

#### API Key Authentication
```bash
curl -H "X-API-Key: YOUR_API_KEY" \
     -H "X-API-Secret: YOUR_API_SECRET" \
     https://api.platform.com/v2/products
```

### Rate Limiting
| Tier | Requests/Hour | Burst | Concurrent |
|------|---------------|-------|------------|
| Starter | 10,000 | 100/sec | 10 |
| Growth | 100,000 | 500/sec | 50 |
| Enterprise | Unlimited | 2000/sec | 200 |

**Rate Limit Headers**:
```
X-RateLimit-Limit: 10000
X-RateLimit-Remaining: 9998
X-RateLimit-Reset: 1640995200
```

## Core APIs

### Products API

#### List Products
```http
GET /v2/products
```

**Parameters**:
| Parameter | Type | Description |
|-----------|------|-------------|
| page | integer | Page number (default: 1) |
| limit | integer | Items per page (max: 100) |
| sort | string | Sort field (price, name, created) |
| filter | object | Filter criteria |
| include | array | Related resources to include |

**Example Request**:
```bash
curl -X GET "https://api.platform.com/v2/products?limit=20&sort=-price&filter[category]=electronics&include=images,reviews" \
  -H "Authorization: Bearer TOKEN"
```

**Example Response**:
```json
{
  "data": [
    {
      "id": "prod_123",
      "type": "product",
      "attributes": {
        "name": "Premium Laptop",
        "sku": "LAP-001",
        "price": 1299.99,
        "currency": "EUR",
        "stock": 45,
        "status": "active"
      },
      "relationships": {
        "images": {
          "data": [
            {"type": "image", "id": "img_456"}
          ]
        },
        "reviews": {
          "data": [
            {"type": "review", "id": "rev_789"}
          ]
        }
      }
    }
  ],
  "meta": {
    "total": 1250,
    "page": 1,
    "per_page": 20
  },
  "links": {
    "self": "/v2/products?page=1",
    "next": "/v2/products?page=2",
    "last": "/v2/products?page=63"
  }
}
```

#### Create Product
```http
POST /v2/products
```

**Request Body**:
```json
{
  "data": {
    "type": "product",
    "attributes": {
      "name": "New Product",
      "sku": "NEW-001",
      "price": 99.99,
      "description": "Product description",
      "category_id": "cat_123",
      "stock": 100,
      "weight": 1.5,
      "dimensions": {
        "length": 10,
        "width": 20,
        "height": 5
      }
    }
  }
}
```

#### Update Product
```http
PATCH /v2/products/{id}
```

#### Delete Product
```http
DELETE /v2/products/{id}
```

### Orders API

#### Create Order
```http
POST /v2/orders
```

**Request Body**:
```json
{
  "data": {
    "type": "order",
    "attributes": {
      "customer_id": "cust_123",
      "items": [
        {
          "product_id": "prod_456",
          "quantity": 2,
          "price": 49.99
        }
      ],
      "shipping_address": {
        "name": "John Doe",
        "street": "123 Main St",
        "city": "Berlin",
        "postal_code": "10115",
        "country": "DE"
      },
      "payment_method": "card",
      "shipping_method": "standard"
    }
  }
}
```

#### Order Status Updates
```http
PUT /v2/orders/{id}/status
```

**Status Flow**:
```
pending → processing → shipped → delivered
           ↓
        cancelled
```

### Customers API

#### Customer Object
```json
{
  "id": "cust_123",
  "email": "redacted-email@example.com",
  "name": "Jane Smith",
  "phone": "+49 30 12345678",
  "addresses": [],
  "metadata": {},
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

#### Customer Endpoints
- `GET /v2/customers` - List customers
- `GET /v2/customers/{id}` - Get customer
- `POST /v2/customers` - Create customer
- `PATCH /v2/customers/{id}` - Update customer
- `DELETE /v2/customers/{id}` - Delete customer
- `GET /v2/customers/{id}/orders` - Customer orders

### Cart API

#### Cart Operations
```javascript
// Add to cart
POST /v2/carts/{session_id}/items
{
  "product_id": "prod_123",
  "quantity": 2,
  "metadata": {}
}

// Update quantity
PATCH /v2/carts/{session_id}/items/{item_id}
{
  "quantity": 3
}

// Remove item
DELETE /v2/carts/{session_id}/items/{item_id}

// Clear cart
DELETE /v2/carts/{session_id}/items

// Checkout
POST /v2/carts/{session_id}/checkout
```

## GraphQL API

### Schema Overview
```graphql
type Query {
  product(id: ID!): Product
  products(
    first: Int
    after: String
    filter: ProductFilter
    sort: ProductSort
  ): ProductConnection!
  
  order(id: ID!): Order
  customer(id: ID!): Customer
}

type Mutation {
  createProduct(input: CreateProductInput!): Product!
  updateProduct(id: ID!, input: UpdateProductInput!): Product!
  deleteProduct(id: ID!): Boolean!
  
  createOrder(input: CreateOrderInput!): Order!
  updateOrderStatus(id: ID!, status: OrderStatus!): Order!
}

type Subscription {
  orderCreated: Order!
  inventoryUpdated(productId: ID!): Inventory!
  priceChanged(productId: ID!): PriceUpdate!
}
```

### Example Queries

#### Complex Product Query
```graphql
query GetProductWithDetails {
  product(id: "prod_123") {
    id
    name
    price
    images {
      url
      alt
    }
    inventory {
      available
      reserved
    }
    reviews(first: 5, sort: NEWEST) {
      edges {
        node {
          rating
          comment
          author {
            name
          }
        }
      }
    }
    relatedProducts(first: 4) {
      id
      name
      price
    }
  }
}
```

#### Batch Operations
```graphql
mutation BatchCreateProducts {
  product1: createProduct(input: {...}) {
    id
  }
  product2: createProduct(input: {...}) {
    id
  }
  product3: createProduct(input: {...}) {
    id
  }
}
```

## Webhooks

### Available Events
| Event | Trigger | Payload |
|-------|---------|---------|
| `order.created` | New order placed | Order object |
| `order.updated` | Order modified | Order object + changes |
| `order.cancelled` | Order cancelled | Order object |
| `product.created` | Product added | Product object |
| `product.updated` | Product modified | Product object + changes |
| `product.out_of_stock` | Stock depleted | Product + inventory |
| `customer.created` | New customer | Customer object |
| `payment.succeeded` | Payment complete | Payment object |
| `payment.failed` | Payment failed | Payment + error |

### Webhook Configuration
```http
POST /v2/webhooks
```

```json
{
  "url": "https://your-site.com/webhook",
  "events": ["order.created", "order.updated"],
  "secret": "your_webhook_secret",
  "active": true
}
```

### Webhook Security
```javascript
// Verify webhook signature
const crypto = require('crypto');

function verifyWebhook(payload, signature, secret) {
  const hash = crypto
    .createHmac('sha256', secret)
    .update(payload)
    .digest('hex');
  
  return hash === signature;
}
```

## Real-time APIs

### WebSocket Connection
```javascript
const ws = new WebSocket('wss://realtime.platform.com');

ws.on('open', () => {
  // Authenticate
  ws.send(JSON.stringify({
    type: 'auth',
    token: 'YOUR_ACCESS_TOKEN'
  }));
  
  // Subscribe to events
  ws.send(JSON.stringify({
    type: 'subscribe',
    channels: ['orders', 'inventory']
  }));
});

ws.on('message', (data) => {
  const event = JSON.parse(data);
  console.log('Event:', event);
});
```

### Server-Sent Events (SSE)
```javascript
const eventSource = new EventSource(
  'https://api.platform.com/v2/events?token=TOKEN'
);

eventSource.addEventListener('order', (e) => {
  const order = JSON.parse(e.data);
  console.log('New order:', order);
});
```

## SDKs & Libraries

### Official SDKs
| Language | Package | Installation |
|----------|---------|--------------|
| JavaScript | @platform/sdk | `npm install @platform/sdk` |
| Python | platform-sdk | `pip install platform-sdk` |
| PHP | platform/sdk | `composer require platform/sdk` |
| Ruby | platform-sdk | `gem install platform-sdk` |
| Go | platform-go | `go get github.com/platform/sdk-go` |
| Java | com.platform.sdk | Maven/Gradle |
| .NET | Platform.SDK | `dotnet add package Platform.SDK` |

### JavaScript SDK Example
```javascript
import { PlatformClient } from '@platform/sdk';

const client = new PlatformClient({
  apiKey: 'YOUR_API_KEY',
  apiSecret: 'YOUR_API_SECRET'
});

// Async/await syntax
async function getProducts() {
  const products = await client.products.list({
    limit: 20,
    filter: { category: 'electronics' }
  });
  return products;
}

// Create order
const order = await client.orders.create({
  customer_id: 'cust_123',
  items: [
    { product_id: 'prod_456', quantity: 2 }
  ]
});
```

## Error Handling

### Error Response Format
```json
{
  "errors": [
    {
      "code": "VALIDATION_ERROR",
      "message": "Invalid input data",
      "field": "email",
      "details": "Email format is invalid"
    }
  ],
  "request_id": "req_abc123",
  "timestamp": "2024-01-15T10:00:00Z"
}
```

### Error Codes
| Code | HTTP Status | Description |
|------|------------|-------------|
| `UNAUTHORIZED` | 401 | Invalid or missing authentication |
| `FORBIDDEN` | 403 | Insufficient permissions |
| `NOT_FOUND` | 404 | Resource not found |
| `VALIDATION_ERROR` | 400 | Invalid input data |
| `RATE_LIMITED` | 429 | Too many requests |
| `SERVER_ERROR` | 500 | Internal server error |
| `SERVICE_UNAVAILABLE` | 503 | Temporary outage |

## Testing

### Sandbox Environment
- Full API functionality
- Test payment cards
- Sample data included
- Webhook testing
- No charges incurred

### Test Credentials
```
API Key: test_pk_1234567890
API Secret: test_sk_0987654321
Test Card: 4242 4242 4242 4242
Test IBAN: DE89 3704 0044 0532 0130 00
```

### Postman Collection
Download our complete API collection:
[platform.com/postman-collection](https://platform.com/postman-collection)

## API Changelog

### Version 2.0 (Current)
- Added GraphQL endpoint
- Improved filtering options
- WebSocket support
- Batch operations
- Response compression

### Version 1.0 (Deprecated)
- Legacy REST API
- Will be sunset: June 2025
- Migration guide available

## Support & Resources

### Documentation
- [API Reference](https://api.platform.com/docs)
- [GraphQL Playground](https://graphql.platform.com/playground)
- [SDK Documentation](https://docs.platform.com/sdks)
- [Webhook Guide](https://docs.platform.com/webhooks)

### Developer Support
- **Email**: redacted-email@example.com
- **Discord**: discord.gg/platform-dev
- **Stack Overflow**: [platform-api] tag
- **Status Page**: status.platform.com

---

*Interactive API Explorer: api.platform.com/explorer*
*Join our Developer Program: platform.com/developers*