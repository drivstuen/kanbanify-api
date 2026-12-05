# Kanbanify API

Backend for **Kanbanify**, a simple Kanban board where users create issues and move them between _To Do_, _In Progress_ and _Done_. Everything is stored in a MySQL database. New issues are automatically classified by Claude as `bug`, `chore` or `task`.

Built with Go, Gin and MySQL. Frontend: [kanbanify](https://github.com/drivstuen/kanbanify)

## Background

This project was built as part of my _minifagprøve_ (a smaller practice version of the Norwegian trade certificate exam, _fagprøve_) in spring 2025. The relevant tasks were:

- **Oppgave 3:** Build Kanbanify, a Kanban board with the columns To Do, In Progress and Done, backed by a database.
- **Oppgave 4:** Extend it with an AI service that sorts each task into one of three categories based on its text.
- **Oppgave 5:** Explain the system architecture (user → backend → storage/AI → frontend) with a database diagram and a sequence diagram.

> The assignment named the categories _Bug_, _Feature_ and _Chore_. This implementation uses `task` in place of _Feature_.

## API

| Method   | Path          | Description                                     |
| -------- | ------------- | ----------------------------------------------- |
| `GET`    | `/issues`     | List all issues                                 |
| `POST`   | `/issue`      | Create an issue (classified automatically)      |
| `PATCH`  | `/issue`      | Update an issue, e.g. move it to another column |
| `DELETE` | `/issues/:id` | Delete an issue                                 |

## Project structure

| Folder     | Contents                                 |
| ---------- | ---------------------------------------- |
| `cfg/`     | Config file for local development        |
| `claude/`  | Claude client that classifies new issues |
| `db/`      | Database access                          |
| `demo/`    | Demo issues used in `DEMO` mode          |
| `handler/` | HTTP handlers, routes and cron jobs      |
| `model/`   | Data models                              |
| `utils/`   | Shared helpers                           |
| `vendor/`  | Vendored Go dependencies                 |

## Configuration

At startup the app reads `./cfg/cfg.yml`.

> **Note:** The `cfg/cfg.yml` in this repo is for **local development only**. Demo and production use their own config, which the deployment's `docker-compose` file provides.

```yaml
port: 8080
environment: DEMO # DEV | DEMO | PROD

claude:
  apiKey: file::./secrets/claudeApiKey.txt # read from a file

db:
  host: file::./secrets/dbHost.txt # read from a file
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

Values written as `file::<path>` are read from that file, so secrets stay out of the config. All secret files live in `secrets/`, which isn't committed.

| File                       | Contents                                 |
| -------------------------- | ---------------------------------------- |
| `secrets/claudeApiKey.txt` | Anthropic API key for classifying issues |
| `secrets/dbHost.txt`       | MySQL host                               |
| `secrets/dbUser.txt`       | MySQL user                               |
| `secrets/dbPassword.txt`   | MySQL password                           |

### Environments

| Value  | Behaviour                                                                          |
| ------ | ---------------------------------------------------------------------------------- |
| `DEV`  | Classifies issues with Claude                                                      |
| `DEMO` | Assigns a random category (`bug`, `chore` or `task`). No AI calls, so no API costs |
| `PROD` | Classifies issues with Claude                                                      |

> The `claude.apiKey` field is required by the config validation in every environment. In `DEMO` mode the key is never used, so any placeholder value works.

### Nightly reset

When `disableCronJobs` is `false`, a job runs on the `resetIssues` schedule. It **deletes all non-demo issues** and restores the demo issues to their default state, so the public demo stays clean.

The dev config leaves it off. Turn it on only in the demo deployment's config. Never enable it against real data.

## Getting started

### Prerequisites

- Go 1.26+
- A MySQL database
- An Anthropic API key (not needed in `DEMO` mode)

### Run locally

```bash
# 1. Add the secrets
mkdir -p secrets
echo "localhost"        > secrets/dbHost.txt
echo "your-db-user"     > secrets/dbUser.txt
echo "your-db-password" > secrets/dbPassword.txt
echo "sk-ant-..."       > secrets/claudeApiKey.txt   # any placeholder works in DEMO mode

# 2. Adjust cfg/cfg.yml if needed

# 3. Run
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

The image contains only the binary. The config (`/app/cfg/cfg.yml`) and secrets come from the `docker-compose` file for each environment (demo or production). They aren't baked into the image or taken from this repo.

> The image targets `linux/arm64`.
