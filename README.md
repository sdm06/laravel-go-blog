# Laravel Go example app

A small example application built with [Laravel Go](https://laravel.com/go) (the official Laravel framework for Go). It demonstrates a Postgres-backed posts flow using Inertia + React, typed validation, route model binding, and session auth.

## Stack

- Go + `go.laravel.com` (Laravel Go)
- Postgres
- Inertia.js + React + Tailwind (Vite)
- In-memory/DB-backed Laravel Go services as configured by the starter

## What it includes

- Web routes for posts (`/`, `/posts`, `/posts/{post}`) rendered with Inertia.
- Session auth: register, login, logout (guest/auth middleware groups).
- Protected post creation (`POST /posts`) with typed form validation.
- Eloquent-style Go models (`models.Post`, `models.User`) with eager loading and route model binding.
- JSON API endpoints: `GET /api/version`, `GET /api/posts`.
- Feature tests using Laravel Go's `laraveltest` harness.

## Project structure

```text
bootstrap/        app bootstrap and middleware
routes/           web and API routes
handlers/         HTTP handlers (auth, posts)
models/           data models
database/         migrations and schema
resources/js/     Inertia React pages
tests/feature/    end-to-end feature tests
```

## Prerequisites

- Go 1.27+
- Node.js 22+
- Postgres running locally
- Laravel CLI (`curl -fsSL https://laravel.com/install.sh | sh`)

## Setup

1. Configure the database in `.env` (the starter defaults to Postgres):

   ```env
   DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/laravel?sslmode=disable
   ```

2. Install dependencies and run migrations:

   ```bash
   npm install
   laravel migrate
   ```

3. Start the app (server + queue worker + Vite):

   ```bash
   npm run dev
   ```

   Then open `http://127.0.0.1:8000`.

## Testing

Run the Go feature tests:

```bash
go test ./...
```

Run frontend checks/build:

```bash
npm run check
npm run build
```

## Useful commands

```bash
laravel migrate
laravel route:list
go test ./...
npm run dev
```

## Notes

This is a small learning/test project for exploring Laravel Go. It is not licensed for distribution.
