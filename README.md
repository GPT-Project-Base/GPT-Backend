# GPT-Backend

GPT-Backend is a Go HTTP API for agents, frames, opinions, relations, and spaces. It uses GORM with SQLite and listens on port `8080`.

## Run locally with Docker Compose

### Prerequisites

Install [Docker Engine](https://docs.docker.com/engine/install/) with the Docker Compose plugin. On Windows, install [Docker Desktop](https://docs.docker.com/desktop/setup/install/windows-install/) and keep it in Linux containers mode. Verify that both are available:

```sh
docker version
docker compose version
```

### Build and start the application

#### Go
Run this command:

```sh
go run .
```

#### Docker Compose
From the repository root, build the image and start the backend:

```sh
docker compose up --build
```

The API is available at `http://localhost:8080`, and Swagger UI is available at `http://localhost:8086/swagger/index.html`. The Compose service is named `backend`.

To run it in the background instead:

```sh
docker compose up --build --detach
```

Check the container status:

```sh
docker compose ps
```

Follow the application logs:

```sh
docker compose logs --follow backend
```

### Available endpoints

Each model supports the following routes, where `<model>` is `agent`, `frame`, `opinion`, `relation`, or `space`:

```text
GET    /<model>/{id}
POST   /<model>
PATCH  /<model>/{id}
DELETE /<model>/{id}
```

For example, create an agent and then retrieve it. The following command uses bash quoting and line continuations:

```sh
curl -i -X POST http://localhost:8080/agent \
  -H 'Content-Type: application/json' \
  -d '{"name":"Example","startPos":0,"willingness":1,"susceptibility":2,"opinions":[3],"confidence":[4]}'

curl -i http://localhost:8080/agent/1
```

On Windows, use one of these variants instead. In PowerShell:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/agent -ContentType 'application/json' -Body '{"name":"Example","startPos":0,"willingness":1,"susceptibility":2,"opinions":[3],"confidence":[4]}'

Invoke-RestMethod http://localhost:8080/agent/1
```

In `cmd.exe`, keep the command on one line and escape the JSON double quotes:

```bat
curl -i -X POST http://localhost:8080/agent -H "Content-Type: application/json" -d "{\"name\":\"Example\",\"startPos\":0,\"willingness\":1,\"susceptibility\":2,\"opinions\":[3],\"confidence\":[4]}"

curl -i http://localhost:8080/agent/1
```

In PowerShell, `curl` can be an alias for `Invoke-WebRequest`, so call `curl.exe` explicitly if you prefer to use cURL there.

### API documentation

Swagger UI provides interactive documentation for every endpoint at:

```text
http://localhost:8086/swagger/index.html
```

The generated OpenAPI 2.0 JSON document is available at `http://localhost:8086/swagger/doc.json`.

After changing handler annotations or DTO schemas, regenerate the files under `docs/` with:

```sh
make docs
```

### Stop the application

If Compose is running in the foreground, press `Ctrl+C`. To stop and remove the containers and network, run:

```sh
docker compose down
```

SQLite data is stored in the Compose-managed `gpt-backend-data` volume, mounted at `/data`. The commands above preserve that volume, so application data remains available the next time you start Compose.

To rebuild the container after changing the code:

```sh
docker compose up --build
```

### Delete local application data

The following command removes the containers, network, **and database volume**. It permanently deletes the local SQLite data:

```sh
docker compose down --volumes
```
