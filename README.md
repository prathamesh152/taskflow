# TaskFlow Backend

A minimal, secure REST API for task management, built with Go and PostgreSQL.

## Running Locally

This project is fully containerized. To run it, you only need Docker installed.

1. Clone the repository:
   `git clone https://github.com/prathamesh152/taskflow.git`
2. Navigate into the directory:
   `cd taskflow`
3. Start the application:
   `docker compose up --build`

The API will be available at `http://localhost:4000`. Database migrations will run automatically on container startup.

## Architecture Decisions

* **Routing (go-chi/chi):** I chose Chi because it is lightweight, idiomatic, and 100% compatible with the standard `net/http` library. It avoids the bloat of massive frameworks like Gin while providing excellent routing capabilities.
* **Database (pgxpool):** I used `pgxpool` instead of `database/sql` because it is specifically optimized for PostgreSQL and provides excellent connection pooling out of the box. I avoided ORMs (as requested) to maintain strict control over the SQL execution.
* **Migrations (golang-migrate):** Migrations are executed automatically via code in `main.go` using `golang-migrate` to ensure a seamless `docker compose up` experience without requiring manual CLI steps.
* **Docker:** I utilized a multi-stage Dockerfile. Stage 1 compiles the Go binary using an Alpine image. Stage 2 runs the compiled binary in a fresh, minimal Alpine container. This keeps the final image size incredibly small and secure.

## Honest Trade-offs & Future Improvements

Due to the time constraint, I made the following intentional trade-offs:
1. **JWT Revocation:** I implemented a 24-hour access token. In a true production environment, I would implement short-lived access tokens (15 mins) paired with secure Refresh Tokens stored in Redis to handle immediate token revocation.
2. **Robust Validation:** While basic validation is present, a production app would utilize a library like `go-playground/validator` to strictly enforce email formats and password complexity, returning the exact `400` structured error format requested in the spec.
3. **Pagination:** The `GET /projects/{id}/tasks` endpoint currently returns all tasks. I would add `LIMIT` and `OFFSET` queries based on `?page=` URL parameters for scalability.