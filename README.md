# weekly-07-totp

RFC 6238 compliant TOTP generation and validation service implemented in Go.

This project was created as part of my weekly development series.

## Features
 - Secret Generation
 - TOTP Code Generation (30s interval)
 - Drift-Aware Validation ([-1, 0, +1] interval)
 - HTTP API
 - Simple HTML Frontend

## Tech Stack
 - Go
 - Docker / Docker Compose

## Getting Started

### Run with Docker
```bash
docker compose up
```
Open http://localhost:8080

## Purpose
The goal of this project was to practice:
 - Implementing RFC 6238 TOTP algorithm
 - Handling time-based synchronization in security protocols
 - Containerized Go development

## Notes
This is a small experimental project focused on learning and implementation rather than production readiness.
