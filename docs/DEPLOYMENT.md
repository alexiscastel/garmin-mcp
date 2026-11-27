# Docker and CasaOS deployment

Run these commands in an Ubuntu or CasaOS host terminal with Docker Engine and Docker Compose v2.

```sh
git clone https://github.com/alexiscastel/garmin-mcp.git
cd garmin-mcp
cp .env.example .env
mkdir -m 700 .secrets
(umask 077 && openssl rand -hex 32 > .secrets/mcp-token)
chmod 0444 .secrets/mcp-token
docker compose build
docker compose up -d --no-build --wait
docker compose run --rm garmin-mcp auth
docker compose run --rm garmin-mcp doctor
docker compose ps
docker compose logs --tail=100 garmin-mcp
```

Keep the `.secrets` directory private. The token file is readable by the unprivileged user through its read-only bind mount. The container runs as UID 10001. The volume at `/data` persists encrypted tokens, their Linux encryption key, and workout operation records. `GET /healthz` reports liveness without checking Garmin.

If a trusted proxy terminates TLS on your build network, run `docker build --secret id=build_ca,src=/path/to/trusted-ca-bundle.pem -t garmin-mcp:local .` using your approved CA bundle.

Before the V2 branch is merged, clone with `git clone --branch feature/garmin-mcp-v2 https://github.com/alexiscastel/garmin-mcp.git` for side-by-side testing.

## Migrate an existing CasaOS deployment

1. Leave the existing CasaOS container and data volume in place. Clone this fork into a separate directory and complete the token setup above.
2. Set `GARMIN_MCP_PORT=8492` and `GARMIN_MCP_IMAGE=garmin-mcp:v2-local` in the new project's `.env` and use a separate project name.

   ```sh
   docker compose -p garmin-mcp-v2 build
   docker compose -p garmin-mcp-v2 up -d --no-build --wait
   docker compose -p garmin-mcp-v2 run --rm garmin-mcp auth
   docker compose -p garmin-mcp-v2 run --rm garmin-mcp doctor
   ```

3. Test the new instance with a local MCP client and the examples in [Workouts](WORKOUTS.md). Sign in separately to avoid racing token refresh across services.
4. When ready, point the HTTPS proxy or gateway to the new loopback port, 8492. For rollback, switch the proxy back to the old instance.
5. Preserve the new Compose project name and volume when restarting or updating it.

For a proxy running in Docker, attach the two services to the same private Docker network and use `http://garmin-mcp:8491` as the backend. Preserve the external allowed hostname.

## Remote MCP and ChatGPT

Terminate TLS on a reverse proxy. Forward `/mcp` with its headers, methods, and streaming responses. Set `GARMIN_MCP_ALLOWED_HOST` to the public MCP hostname and recreate the container. Compose publishes its host port only on loopback.

Example Caddy site for bearer-capable clients, using a hostname you own:

```caddyfile
garmin.example.net {
    handle /mcp {
        reverse_proxy 127.0.0.1:8491 {
            flush_interval -1
        }
    }
    handle {
        respond 404
    }
}
```

Connect bearer-capable clients to `https://garmin.example.net/mcp` with the deployment token in an Authorization header. Keep the token out of URLs, proxy logs, and shared client configuration. To rotate it, replace the file and recreate the container.

For a ChatGPT custom MCP app that requires OAuth, put an MCP-compatible OAuth gateway in front of this service. It must publish OAuth discovery metadata, validate user access and token audience for every MCP request, and inject the private deployment bearer token on the private backend connection. In ChatGPT, enable custom MCP connections if available, enter the gateway's HTTPS `/mcp` URL, select OAuth, and sign in. The OAuth gateway is a separate component. End-to-end ChatGPT sign-in and form elicitation are unverified. Clients without an approval interaction cannot execute workout writes.

## Update and roll back

Use a stable project name for Compose. For local builds using the default image name, replace `garmin-mcp:local` with your image tag if set:

```sh
docker image tag garmin-mcp:local garmin-mcp:rollback
git pull --ff-only
docker compose build
docker compose up -d --no-build --wait
```

To roll back while keeping the volume:

```sh
GARMIN_MCP_IMAGE=garmin-mcp:rollback docker compose up -d --no-build --wait
```

Update the image in `.env` to establish the permanent choice. Keep a compatible backup of the state volume and encryption key. Running `docker compose down -v` deletes persisted state.

After a container image has been published:

```sh
docker pull ghcr.io/alexiscastel/garmin-mcp:main
GARMIN_MCP_IMAGE=ghcr.io/alexiscastel/garmin-mcp:main docker compose up -d --no-build --wait
```

Set `GARMIN_MCP_IMAGE` in `.env` to retain the choice. Pull a specific version tag before a rollback to a released version.

## GitHub Actions and releases

Enable Actions for the fork. In [Actions](https://github.com/alexiscastel/garmin-mcp/actions), open the Release workflow on `main` and use **Run workflow**. Leave the version blank for the Linux AMD64 and ARM64 `main` image. For a binary and container release, first push a reviewed semantic version tag on a commit reachable from `main`, then enter that tag in the workflow form.

If GHCR denies package writes, grant the fork Actions access in **Manage Actions access** on the package. Set the package visibility or configure read credentials on the deployment host.
