# gateway-ts

The TypeScript / Express gateway for the multi-stack demo. It reports its own
health and version, and lists the other services in the stack.

It listens on port `3000` by default. Set the `PORT` environment variable to
override it.

## Endpoints

| Method | Path | Description | Example response |
| --- | --- | --- | --- |
| `GET` | `/health` | Liveness check | `{ "status": "ok" }` |
| `GET` | `/services` | Lists the other services and their ports | `{ "services": [{ "name": "catalog-go", "port": 3001 }, ...] }` |
| `GET` | `/version` | Identifies the responding service and its version | `{ "service": "gateway-ts", "version": "0.1.0" }` |

## Build, test, run

Run these inside `services/gateway-ts`:

| Task | Command |
| --- | --- |
| Install | `npm ci` |
| Test | `npm test` |
| Lint | `npm run lint` |
| Typecheck | `npm run typecheck` |
| Run | `npm run build && npm start` |
