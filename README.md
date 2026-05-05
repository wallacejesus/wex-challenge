# WEX Challenge - Purchase Transactions API

Backend API in Go that stores purchase transactions in USD and retrieves them converted to a target country currency using U.S. Treasury Reporting Rates of Exchange.

## Project Goals

- Persist purchase transactions with validations.
- Retrieve a transaction in a target currency using a rate active on or before purchase date.
- Enforce 6-month maximum lookback for rate conversion.
- Run fully with Docker Compose (no local runtime installation required besides Docker).
- Use TDD and automation tests.
- Include CI/CD pipeline for test, image publish and optional deploy.

## Folder Structure

- `API`: Go API service (HTTP + business rules + integration with Treasury API + tests).


## Requirements Implemented

### Requirement 1 - Store Purchase Transaction

POST endpoint stores transaction with:

- `description`: required, max 50 chars.
- `transaction_date`: required, format `YYYY-MM-DD`.
- `purchase_amount`: required, positive, rounded to nearest cent.
- `id`: generated UUID.

When no id is provided on retrieval, the API returns the list of stored purchases through `GET /api/v1/purchases`.

### Requirement 2 - Retrieve Purchase in Target Currency

GET endpoint retrieves:

- purchase id
- description
- transaction date
- original USD amount
- exchange rate used
- target currency
- converted amount (2 decimal places)

Conversion rule implementation:

- Uses exchange rate with date `<= transaction_date`.
- Rate must be within last 6 months from purchase date.
- If unavailable, returns `422` with conversion-unavailable error.

## Tech Stack

- Go 1.22
- Chi Router
- GORM (ORM)
- SQLite (embedded in API container)
- Swaggo (Swagger UI and OpenAPI docs)
- Docker Compose
- GitHub Actions (CI/CD)

## Security, Performance, Scalability Notes

- Config and secrets managed by environment variables (`.env`).
- API endpoints are protected with HTTP Basic Auth (`Authorization: Basic base64(user:password)`).
- Swagger UI is public, and you should authenticate using the `Authorize` button before trying endpoints.
- Minimal secure headers (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`).
- HTTP and external-client timeouts configured.
- DB pool tuning for SQLite (`max open`, `max idle`, connection lifetime).
- Money stored as integer cents in database to avoid floating point drift.
- API container uses distroless non-root runtime image.
- Table migration is executed automatically on startup (`AutoMigrate`).

## Environment Variables

Copy `.env.example` to `.env` and adjust values:

- `APP_PORT` : API port, default `8080`S
- `SQLITE_DB_PATH` : It`s the path where database file is stored
- `AUTH_USER` : It`s username for HTTP Basic Auth
- `AUTH_PASSWORD` : It`s password for HTTP Basic Auth
- `TREASURY_RATES_URL` : It`s the base URL for Treasury API

## Running Locally (Docker Compose)

1. Create `.env`:

```bash
cp .env.example .env
```

2. Start containers:

```bash
docker compose up --build
```

3. API available at:

```text
http://localhost:8080
```

4. Swagger UI available at:

```text
http://localhost:8080/swagger/index.html
```

5. Authentication for all routes:

- Header format: `Authorization: Basic <base64(user:password)>`
- Credentials source: `.env` (`AUTH_USER` and `AUTH_PASSWORD`)

Example to generate token:

```bash
echo -n "admin:change_me" | base64
```

Then call API:

```bash
curl -H "Authorization: Basic YWRtaW46Y2hhbmdlX21l" http://localhost:8080/api/v1/purchases
```

## API Contract

### Create Purchase

`POST /api/v1/purchases`

This endpoint satisfies Requirement 1.

Request:

```json
{
  "description": "Lunch",
  "transaction_date": "2025-04-20",
  "purchase_amount": 42.57
}
```

Response `201`:

```json
{
  "id": "7bb5b8d7-a6d6-4b2f-b881-8f6e9ccf74e1",
  "description": "Lunch",
  "transaction_date": "2025-04-20",
  "purchase_amount": 42.57
}
```

Swagger usage for this endpoint:

1. Open `http://localhost:8080/swagger/index.html`.
2. Click `Authorize`.
3. In `basicAuth`, fill username with `AUTH_USER` and password with `AUTH_PASSWORD`.
4. Click `Authorize` in the dialog and then `Close`.
5. Expand `POST /api/v1/purchases`.
6. Click `Try it out`.
7. Fill payload and execute.
8. Validate `201` response with generated `id`.

### Retrieve Purchase in Target Currency

`GET /api/v1/purchases/{id}?target_currency=Brazil-Real`

Response `200`:

```json
{
  "id": "7bb5b8d7-a6d6-4b2f-b881-8f6e9ccf74e1",
  "description": "Lunch",
  "transaction_date": "2025-04-20",
  "original_usd_amount": 42.57,
  "exchange_rate": 5.12,
  "target_currency": "Brazil-Real",
  "converted_amount": 217.96
}
```

Error `422` example:

```json
{
  "error": "purchase cannot be converted to target currency"
}
```

### List Purchases (No ID)

`GET /api/v1/purchases`

Response `200`:

```json
[
  {
    "id": "7bb5b8d7-a6d6-4b2f-b881-8f6e9ccf74e1",
    "description": "Lunch",
    "transaction_date": "2025-04-20",
    "purchase_amount": 42.57
  }
]
```

List purchases converted to a target currency:

`GET /api/v1/purchases?target_currency=Brazil-Real`

Response `200`:

```json
[
  {
    "id": "7bb5b8d7-a6d6-4b2f-b881-8f6e9ccf74e1",
    "description": "Lunch",
    "transaction_date": "2025-04-20",
    "original_usd_amount": 42.57,
    "exchange_rate": 5.12,
    "target_currency": "Brazil-Real",
    "converted_amount": 217.96
  }
]
```

## TDD and Test Automation

Tests included:

- Service layer tests for rounding, conversion success, conversion failure.
- Treasury client tests for valid-rate selection and no-rate behavior.
- HTTP handler tests for end-to-end route behavior in memory.

Run tests:

```bash
cd API
go test ./... -v
```

## CI/CD

GitHub Actions workflow: `.github/workflows/ci-cd.yml`

- CI:
  - Checkout
  - Setup Go
  - Download dependencies
  - Run test suite
- CD:
  - Build and push Docker image to GHCR on `main`
  - Optional SSH deployment if secrets are provided:
    - `DEPLOY_HOST`
    - `DEPLOY_USERNAME`
    - `DEPLOY_SSH_KEY`

