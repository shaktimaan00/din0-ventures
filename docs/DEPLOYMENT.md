# Deployment Guide

> **Project**: Dino Ventures Wallet Service  
> **Last Updated**: 2026-02-21

---

## Fly.io Deployment

### Prerequisites

1. Install Fly CLI:
   ```bash
   # macOS
   brew install flyctl
   
   # Linux
   curl -L https://fly.io/install.sh | sh
   ```

2. Sign up and authenticate:
   ```bash
   fly auth signup
   # or
   fly auth login
   ```

### Initial Setup

1. **Create the Fly.io app:**
   ```bash
   fly apps create dino-wallet-service
   ```

2. **Create a PostgreSQL database:**
   ```bash
   fly postgres create --name dino-wallet-db
   ```

3. **Attach the database to the app:**
   ```bash
   fly postgres attach dino-wallet-db --app dino-wallet-service
   ```
   This automatically sets the `DATABASE_URL` secret.

4. **Set additional secrets (if needed):**
   ```bash
   fly secrets set LOG_LEVEL=info --app dino-wallet-service
   ```

### Deploy

```bash
# Deploy the application
fly deploy

# View logs
fly logs

# Open the app in browser
fly open
```

### Run Migrations

```bash
# SSH into the running machine
fly ssh console

# Run migrations (migrations are copied to /app/migrations)
# You'll need to install migrate tool or run via Go
```

Alternatively, add a release command to `fly.toml`:
```toml
[deploy]
  release_command = "/app/migrate -path /app/migrations -database $DATABASE_URL up"
```

### Smoke Tests

After deployment, verify the service is running:

```bash
# Get the app URL
APP_URL=$(fly info --json | jq -r '.Hostname')

# Health check
curl -s https://$APP_URL/health
# Expected: {"status":"healthy","timestamp":"..."}

# Readiness check
curl -s https://$APP_URL/ready
# Expected: {"status":"ready"}

# List asset types
curl -s https://$APP_URL/api/v1/asset-types
```

### Scaling

```bash
# Scale to 2 instances
fly scale count 2

# Scale VM size
fly scale vm shared-cpu-1x --memory 512

# View current scale
fly scale show
```

### Monitoring

```bash
# View application status
fly status

# View metrics
fly dashboard

# View logs
fly logs --app dino-wallet-service
```

---

## CI/CD Pipeline

The project includes GitHub Actions workflows:

### `.github/workflows/ci.yml`
- Runs on every push and PR
- Linting with golangci-lint
- Unit tests with race detection
- Docker build verification

### `.github/workflows/deploy.yml`
- Runs on push to `main` branch
- Runs tests first
- Deploys to Fly.io on success

### Setup GitHub Actions

1. Generate a Fly.io API token:
   ```bash
   fly tokens create deploy
   ```

2. Add to GitHub repository secrets:
   - Go to Settings → Secrets → Actions
   - Add `FLY_API_TOKEN` with the token value

---

## Environment Variables

| Variable | Production Value | Notes |
|----------|-----------------|-------|
| `DATABASE_URL` | (set by fly postgres attach) | Managed by Fly.io |
| `SERVER_PORT` | `8080` | Internal port |
| `LOG_LEVEL` | `info` | Use `debug` for troubleshooting |
| `LOG_FORMAT` | `json` | Structured logging |
| `DB_MAX_OPEN_CONNS` | `10` | Adjust based on DB plan |
| `SERVER_SHUTDOWN_TIMEOUT` | `30s` | Graceful shutdown |

---

## Live Deployment

After successful deployment:

- **App URL**: `https://dino-wallet-service.fly.dev`
- **Health**: `https://dino-wallet-service.fly.dev/health`
- **Ready**: `https://dino-wallet-service.fly.dev/ready`
- **API Base**: `https://dino-wallet-service.fly.dev/api/v1`

