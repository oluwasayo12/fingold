# FinGold Backend Service

A production-ready fintech wallet system built with Goravel (Go).

## Tech Stack

- **Framework**: Goravel (Go)
- **Database**: PostgreSQL
- **Auth**: JWT
- **Queue/Cache**: Redis
- **Containerization**: Docker + Docker Compose

## Features

- **User Registration**: Encrypted BVN/NIN storage (AES-256).
- **Authentication**: JWT Login, Email Verification (OTP).
- **Multi-Currency Wallet**: NGN, USD, GHS.
- **Ledger System**: Double-entry accounting, dynamic balance calculation.
- **Cray Integration**: Virtual Accounts, Payouts, Webhooks.
- **Security**: Idempotency, Race Condition Handling (DB Locks), Rate Limiting.

## Setup

1. **Clone Repository**
   ```bash
   git clone https://github.com/goravel/fingold.git
   cd fingold
   ```

2. **Environment Variables**
   Copy `.env.example` to `.env` and configure:
   ```bash
   cp .env.example .env
   ```
   Set `BVN_ENCRYPTION_KEY` to a 32-byte string.

3. **Docker Setup**
   ```bash
   docker-compose up -d
   ```

4. **Run Migrations**
   ```bash
   go run main.go artisan migrate
   ```
   (Note: You might need to build the app first or use `air` for hot reload)

## API Endpoints

### Auth
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/verify`

### Dashboard
- `GET /api/v1/dashboard`

### Transactions
- `GET /api/v1/transactions`
- `POST /api/v1/payout` (Initiate Withdrawal)

### Webhooks
- `POST /api/v1/webhooks/cray`

## Architecture

- **Controllers**: Handle HTTP requests and validation.
- **Services**: Contain business logic (Auth, Ledger, Cray).
- **Repositories**: Handle database interactions.
- **Models**: GORM structs.

## Security Features

- **Encryption**: BVN/NIN encrypted using AES-256-GCM.
- **Ledger**: Uses `LockForUpdate` (SELECT ... FOR UPDATE) to prevent race conditions during withdrawals.
- **Idempotency**: Enforced via `Idempotency-Key` header and unique constraint on transactions.
