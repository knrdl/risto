# risto

Minimal shopping list webapp + MCP server, rewritten in Go from the original Rust implementation.


Serves the web app and the MCP endpoint on the same port. The MCP server is available at `/mcp` using the Streamable HTTP transport.

### configuration (environment variables)

| Variable | Default | Description |
|---|---|---|
| `RISTO_ADDR` | `0.0.0.0:8080` | HTTP listen address |
| `RISTO_DATA_DIR` | `data` | Directory for `items.txt` and `favorites.json` |
| `RISTO_WWW_DIR` | `www` | Directory for static web assets |

## HTTP API

Same routes as the Rust version:

| Method | Path | Description |
|---|---|---|
| `GET` | `/` or `/index.html` | Web app |
| `GET` | `/manifest.json` | PWA manifest |
| `GET` | `/images/logo-*.png` | Logo images |
| `GET` | `/favorites.json` | Favorite items (name -> emoji) |
| `GET` | `/items` | List all items (one per line) |
| `POST` | `/items/{name}` | Add item (sorted, deduplicated) |
| `DELETE` | `/items/{name}` | Remove item |
| `POST` | `/mcp` | MCP Streamable HTTP endpoint |

## MCP tools

Available at `http://localhost:8080/mcp`:

| Tool | Description |
|---|---|
| `risto_list_items` | Get all items on the Risto shopping list |
| `risto_add_item` | Add an item (sorted, deduplicated) |
| `risto_remove_item` | Remove an item by name |
| `risto_list_favorites` | Get favorite items with emojis |
| `risto_clear_list` | Remove all items |

### MCP resource

| URI | Description |
|---|---|
| `risto://items` | Current shopping list as `text/plain` |

### MCP client configuration

For clients that support Streamable HTTP (e.g. Claude Desktop with remote MCP support):

```json
{
  "mcpServers": {
    "risto": {
      "url": "http://localhost:8080/mcp"
    }
  }
}
```

## test

```shell
docker run -it --rm -p8080:8080 ghcr.io/knrdl/risto
```

## deployment

Docker Compose:

```yaml
services:
  risto:
    image: ghcr.io/knrdl/risto
    hostname: risto
    restart: always
    ports:
      - 8080:8080
    volumes:
      - ./data:/data  # see data folder for examples
    cpus: 1
    mem_limit: 250mb
```
