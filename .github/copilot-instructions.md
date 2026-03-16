# Tuende - Copilot Instructions

## Project Overview
Tuende is a weekend event planning app for young professionals in Nairobi. It solves the "Tuende wapi?" (Where shall we go?) problem by making group coordination easy through integrated M-Pesa payments.

## Tech Stack
- **Backend**: Go 1.21+ with Gin framework, GORM ORM, PostgreSQL
- **Frontend**: Next.js 14 with App Router, Tailwind CSS
- **Payments**: M-Pesa Daraja API (STK Push)
- **Messaging**: WhatsApp Business API for reminders

## Project Structure
```
tuende/
├── backend/           # Go backend with Gin
│   ├── cmd/server/    # Main entry point
│   ├── internal/      # Application code
│   │   ├── api/       # HTTP handlers
│   │   ├── service/   # Business logic
│   │   ├── repository/# Database access
│   │   ├── model/     # Data models
│   │   └── config/    # Configuration
│   └── pkg/           # External integrations (M-Pesa, WhatsApp)
└── frontend/          # Next.js frontend
    ├── app/           # App Router pages
    ├── components/    # React components
    └── lib/           # Utilities
```

## Key Concepts
- **Events**: Public/venue events that users can discover
- **Hangouts**: Private group plans created from events or custom
- **RSVPs**: User commitment to a hangout (linked to payment)
- **Payments**: M-Pesa STK Push for instant mobile payments

## Development Guidelines
- Use UUID for all primary keys
- All API responses should use consistent JSON structure
- M-Pesa integration uses Daraja 2.0 API
- Phone numbers should be in format 254XXXXXXXXX
- All prices are in KES (Kenyan Shillings)

## Running the Project
```bash
# Start PostgreSQL
docker-compose up -d

# Run backend
cd backend && go run cmd/server/main.go

# Run frontend
cd frontend && npm run dev
```
