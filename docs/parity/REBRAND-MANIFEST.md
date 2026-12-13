# Migrating to Knowva One

The canonical project is `theprometheusorg/knowva-one`. Go modules use `github.com/theprometheusorg/knowva-one`, the CLI remains `kni`, and images use the `theprometheusorg/knowva-one-*` namespace. Version numbers retain the inherited release history. Build from source until releases exist under the new namespace.

## Existing deployments

1. Back up the database, vector stores, object storage, signing keys, encryption keys, app configuration and local files. Stop the old services before attaching a replacement to the same data. Keep the previous deployment available for rollback.
2. Copy your environment configuration and rename the previous product prefix to `KNOWVA_ONE_`. The Go server accepts the previous prefix when loading the environment and gives the new spelling priority. Update Compose, CLI, scripts and worker environments explicitly.
3. Match the existing Compose project name, volumes, Helm release and persistent volume claims. Check the rendered configuration before starting. The container and network names have changed. Preserve the previous database name, collection names, Redis namespace, search indexes, buckets and object prefixes explicitly where needed. New defaults include `knowva-one` and `knowva_one_embeddings`.
4. For Lite, migrate the SQLite file to the configured `DB_PATH` and copy uploads to `~/.knowva-one/data/files`. On macOS the app uses `~/Library/Application Support/Knowva One Lite/`. Include the existing signing key. Update CLI profiles under the new configuration directory and sign in again.
5. Build and start with `docker compose up -d --build`. Verify login, an existing document, retrieval, file download and a background job before routing traffic. If rollback is necessary, stop the new services and restore the snapshot with the original configuration.

## Integrations

- Embed hosts load `/knowva-one-widget.js`, call `KnowvaOne.init`, and issue JWTs with audience `knowva-one`. Webhooks use `X-KnowvaOne-Signature`.
- Reconfigure clients that store `knowva-one://` resource links, MCP tool names, browser preferences or session tokens. The built-in assistant keeps its stored ID so existing sessions remain linked. Existing records and browser storage are not rewritten automatically.
- Rebuild Go clients with the new imports. The Python MCP distribution is `knowva-one-mcp`. The DeepSeek Harness plugin is `@theprometheusorg/dsh-knowva-one` and its default tool prefix is `knowva_one`.
- The hosted model provider and third-party ClawHub skill keep their own identifiers. See [attribution](../../UPSTREAM-ATTRIBUTION.md) and the [branding audit](../../BRANDING-AUDIT.md).
