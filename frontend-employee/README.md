# Employee Inventory Frontend

A minimal React/Vite app for employee-only inventory management (Cognito-protected).

## Setup

1. Copy `.env.example` to `.env` and fill values:
    - `VITE_BACKEND_URL` pointing to your Go API
    - Cognito: domain, region, user pool ID, client ID
    - Redirect/logout URIs matching your Cognito app client settings
2. Install deps: `npm install`
3. Run dev server: `npm run dev` (defaults to port 5174)

## Auth flow

- Uses Cognito Hosted UI (implicit/SPA token flow). After login, tokens returned in `#` fragment at `/callback`.
- Access token is stored in localStorage and sent as `Authorization: Bearer <token>` for protected inventory mutations.

## Available pages

- `/` Inventory dashboard (requires auth)
- `/login` starts Hosted UI login
- `/callback` parses tokens from Cognito and redirects back

## API endpoints used

- `GET /api/stores`
- `GET /api/products`
- `GET /api/stores/:id/inventory`
- `POST /api/stores/:id/inventory`
- `PUT /api/stores/:id/inventory/:productId`
- `DELETE /api/stores/:id/inventory/:productId`
