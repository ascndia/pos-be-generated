# Generated API

This API is auto-generated from YAML specifications.

## Setup

1. Install dependencies: `go mod tidy`
2. Run the server: `go run .`

## Authentication
- Strategy: jwt
- Login endpoint: `POST /auth/login`

## Endpoints
### Branches

- **Base URL**: /branches
- **CREATE** /branches
- **DELETE** /branches
- **FETCH** /branches
- **UPDATE** /branches
### Dashboard

- **GET** /dashboard - Analytics dashboard
### Inventory_logs

- **Base URL**: /inventory/logs
- **CREATE** /inventory/logs
### Items

- **Base URL**: /items
- **CREATE** /items
- **DELETE** /items
- **FETCH** /items
- **UPDATE** /items
### Orders

- **Base URL**: /orders
- **CREATE** /orders
- **FETCH** /orders
- **UPDATE** /orders
### Payments

- **Base URL**: /payments
- **CREATE** /payments
### Users

- **Base URL**: /users
- **CREATE** /users
- **FETCH** /users
- **LOGIN** /users
- **UPDATE** /users

## Models
### Branches

Fields:
- `created_at`: datetime
- `id`: uint
- `location`: string
- `name`: string
- `updated_at`: datetime
### Inventory_logs

Fields:
- `branch_id`: uint
- `created_at`: datetime
- `delta`: int
- `id`: uint
- `item_id`: uint
- `reason`: string
### Items

Fields:
- `barcode`: string
- `branch_id`: uint
- `category`: string
- `created_at`: datetime
- `id`: uint
- `name`: string
- `price`: float64
- `stock`: int
- `updated_at`: datetime
### Orders

Fields:
- `branch_id`: uint
- `created_at`: datetime
- `customer_name`: string
- `id`: uint
- `status`: string
- `table_number`: string
- `total`: float64
- `updated_at`: datetime
### Payments

Fields:
- `amount`: float64
- `id`: uint
- `method`: string
- `order_id`: uint
- `paid_at`: datetime
### Users

Fields:
- `active`: bool
- `branch_id`: uint
- `created_at`: datetime
- `email`: string
- `id`: uint
- `password_hash`: string
- `roles`: string[]
- `updated_at`: datetime
- `username`: string