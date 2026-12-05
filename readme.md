## Configuration

At startup the app reads `./cfg/cfg.yml`.

> **Note:** The `cfg/cfg.yml` in this repo is for **local development only**. Demo and production use their own config, which the deployment's `docker-compose` file provides.

```yaml
port: 8080
environment: DEMO # DEV | DEMO | PROD

claude:
  model: claude-2.0 # or claude-1.3
  apiKey: file::./secrets/claudeApiKey.txt # read from a file

db:
  host: file::./secrets/db-host.txt # read from a file
  port: 3306
  user: file::./secrets/dbUser.txt # read from a file
  password: file::./secrets/dbPassword.txt # read from a file
  name: kanbanify
  driver: mysql
  sslMode: true

cronJobs:
  disableCronJobs: true
  resetIssues: 0 1 * * * # every day at 01:00
```

Values written as `file::<path>` are read from that file, so secrets stay out of the config.

### Environment variables

| Variable         | Required                        | Description                              |
| ---------------- | ------------------------------- | ---------------------------------------- |
| `CLAUDE_API_KEY` | When `environment` isn't `DEMO` | Anthropic API key for classifying issues |

### Environments

| Value  | Behaviour                                               |
| ------ | ------------------------------------------------------- |
| `DEV`  | Classifies issues with Claude                           |
| `DEMO` | Assigns a random variant (no AI calls, so no API costs) |
| `PROD` | Classifies issues with Claude                           |

The nightly reset job runs only when `disableCronJobs` is `false`. The dev config leaves it off. Turn it on in the demo deployment's config.

## Getting started

### Prerequisites

- Go 1.26+
- A MySQL database
- An Anthropic API key (not needed in `DEMO` mode)

### Run locally

```bash
# 1. Add the database password
mkdir -p secrets
echo "your-db-password" > secrets/dbPassword.txt

# 2. Adjust cfg/cfg.yml if needed

# 3. Run
export CLAUDE_API_KEY=sk-ant-...   # skip this in DEMO mode
go run .
```

The API starts on `http://localhost:8080`. To use it from the frontend, set `API_URL=http://localhost:8080` in the frontend's `.env.local`.

> Dependencies are vendored in `vendor/`, so a local build doesn't need access to the private `Sigdriv/go-pkg` module.

## Docker

The image is built in two stages: the Go binary is compiled, then copied into a minimal Alpine image. Downloading the private Go module needs a GitHub token, passed in as a build secret:

```bash
docker build --secret id=github_token,env=GITHUB_TOKEN -t kanbanify-api .
```

### Deployment

The image contains only the binary. The config (`/app/cfg/cfg.yml`), secrets and environment variables come from the `docker-compose` file for each environment (demo or production). They aren't baked into the image or taken from this repo.

> The image targets `linux/arm64`.
