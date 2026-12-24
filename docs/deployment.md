# Deployment guide

## Local production-shaped deployment

From the repository root:

```sh
docker compose -f deploy/docker-compose.yml up --build
```

This starts the Go API on port 8080 and the Nginx-served dashboard on port
3000. The backend runs as the `nonroot` user and writes SQLite and the custom
index snapshot to the named `retrievix-data` volume. The frontend runs as the
unprivileged Nginx user and proxies `/api/` to the backend service.

Health checks cover both containers. To stop the application while retaining
data, use `docker compose -f deploy/docker-compose.yml down`; do not add `-v`
unless the persistent database and index should be removed.

## Configuration

Copy `.env.example` for local non-Compose runs. Compose sets container-safe
paths explicitly. The supported runtime settings are HTTP address, database
path, index path, ingestion workers, document/request limits, and log format.
JSON logs are the default for container aggregation; `text` is useful for local
interactive development.

## Optional cloud deployment

The two images can be deployed to a managed container platform such as AWS ECS,
Google Cloud Run, Azure Container Apps, or a Kubernetes cluster. The API image
needs a persistent writable volume mounted at `/var/lib/retrievix`; the
frontend image is stateless. Configure a health check against `/api/v1/health`
for the API and `/` for the frontend, and expose only the frontend publicly if
the reverse proxy is the intended entry point.

No cloud account, paid resource, registry, or hosted database is provisioned by
this project. Production deployment should additionally choose a backup policy,
TLS termination, secrets mechanism, resource limits, and an operational logging
destination before exposing the service to users.
