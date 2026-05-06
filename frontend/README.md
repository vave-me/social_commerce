# premier-goal - Premier Sports Hub

A modern sports platform for live matches, tickets, and video streaming, built with Next.js 15 and designed following Premier League aesthetics.

## Features

- 🎟️ **Match Tickets** - Browse and purchase tickets for upcoming matches
- 📺 **Live Streaming** - Watch matches, highlights, and exclusive content
- 📊 **League Tables** - Real-time league standings and statistics
- 🗓️ **Fixtures** - Upcoming match schedules and results
- 🌍 **Internationalization** - Support for multiple languages (EN, DE, PL, IT)
- 📱 **Responsive Design** - Mobile-first approach with PWA support
- 🎨 **Premier League Theme** - Official colors and design patterns

## Tech Stack

- **Framework**: Next.js 15 (App Router)
- **State Management**: Redux Toolkit
- **Data Fetching**: TanStack React Query
- **Styling**: CSS Modules
- **Internationalization**: next-intl
- **Authentication**: JWT-based
- **APIs**: RESTful microservices

## Getting Started

### Prerequisites

- Node.js 18+
- npm or yarn
- Backend services running (tickets, streams)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Set up environment variables:
```bash
cp .env.example .env.local
```

4. Configure your environment variables:
```
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
NEXT_PUBLIC_TICKETS_API_URL=http://localhost:8090
NEXT_PUBLIC_STREAMS_API_URL=http://localhost:8091
```

### Development

Run the development server:
```bash
npm run dev
```

Open [http://localhost:3000](http://localhost:3000) to view the application.

### Building for Production

1. Build the application:
```bash
npm run build
```

2. Start the production server:
```bash
npm start
```

Or use the standalone build:
```bash
npm run start:standalone
```

## Project Structure

```
src/
├── app/                    # Next.js app router pages
│   └── [locale]/          # Internationalized routes
├── components/            # React components
│   ├── Games/            # Match/ticket components
│   ├── Streams/          # Video streaming components
│   ├── Fixtures/         # Match fixtures widget
│   ├── LeagueTable/      # League standings
│   └── Header/           # Navigation components
├── api/                   # API clients
│   └── client/           # Service-specific clients
├── hooks/                # Custom React hooks
├── redux/                # Redux store and slices
├── i18n/                 # Internationalization
└── styles/               # Global styles and themes
```

## API Integration

The application integrates with two main microservices:

### Tickets API
- Match management
- Ticket purchasing
- Stadium information
- Season tickets

### Streams API
- Video content management
- Live streaming
- Series/episodes
- User watch progress

## Performance Optimizations

- **Image Optimization**: Next.js Image component with lazy loading
- **Code Splitting**: Automatic code splitting by route
- **Bundle Optimization**: Tree shaking and minification
- **Caching**: React Query with cache persistence
- **SSG/ISR**: Static generation with incremental updates

## Deployment

### Vercel (Recommended)
```bash
vercel --prod
```

### Docker
```bash
docker build -t premier-goal .
docker run -p 3000:3000 premier-goal
```

### PM2
```bash
npm run build
pm2 start npm --name "premier-goal" -- start
```

## Environment Variables

See `.env.example` for all available environment variables.

Key variables:
- `NEXT_PUBLIC_APP_NAME` - Application name
- `NEXT_PUBLIC_API_BASE_URL` - Main API endpoint
- `NEXT_PUBLIC_TICKETS_API_URL` - Tickets service endpoint
- `NEXT_PUBLIC_STREAMS_API_URL` - Streams service endpoint

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Testing

Run tests:
```bash
npm test
```

Run tests with coverage:
```bash
npm run test:coverage
```

## License

This project is licensed under the MIT License.