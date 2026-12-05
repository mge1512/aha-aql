<!-- generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd -->

# mcp-server-aha-aql

mcp-server-aha-aql is a small MCP server for Aha!, the product management
service. MCP (Model Context Protocol) is the protocol that connects a
language model to tools. The server gives the model two tools and one
language, AQL. AQL is a small SQL dialect:

- the tool `query` reads (SELECT, DESCRIBE);
- the tool `execute` changes one record (INSERT, UPDATE, DELETE).

The server calls the Aha! REST API, version 1, at
`https://<subdomain>.aha.io/api/v1`. It sends requests to no other host.

## Installation

The packages come from the Open Build Service (OBS). There is no
installation with curl.

```
zypper install mcp-server-aha-aql      # openSUSE, SUSE Linux Enterprise
dnf install mcp-server-aha-aql         # Fedora
apt install mcp-server-aha-aql         # Debian, Ubuntu
```

A container image is built from the `Containerfile`. Its entry point is
http mode on `127.0.0.1:8080`.

## Invocation

```
mcp-server-aha-aql stdio   [subdomain=NAME] [api-key-file=PATH] [default-product=PRODUCT] [read-only=true]
mcp-server-aha-aql http    [listen=HOST:PORT] [subdomain=NAME] [default-product=PRODUCT] [read-only=true]
mcp-server-aha-aql query   query=STATEMENT [subdomain=NAME] [api-key-file=PATH] [default-product=PRODUCT] [read-only=true]
mcp-server-aha-aql execute statement=STATEMENT [dry-run=true] [subdomain=NAME] [api-key-file=PATH] [default-product=PRODUCT] [read-only=true]
mcp-server-aha-aql --version
```

The first word selects the mode:

| Word | Effect |
|---|---|
| `stdio` | MCP on standard input and output. An MCP host starts the server as a subprocess. |
| `http` | MCP on HTTP: `POST /mcp` and `GET /mcp`. The default address is `127.0.0.1:8080`; change it with `listen=HOST:PORT`. |
| `query` | Manual mode: one call of the tool `query`, then the program ends. |
| `execute` | Manual mode: one call of the tool `execute`, then the program ends. |

An unknown first word gives
`error: unknown transport '<word>'. Valid: stdio, http, query, execute`
and the exit code 2.

### stdio mode

```
mcp-server-aha-aql stdio subdomain=mycompany api-key-file=/home/me/.config/aha/api-key default-product=DEMO
```

An example for an MCP host configuration:

```yaml
mcpServers:
  aha:
    type: local
    command: ["mcp-server-aha-aql", "stdio", "subdomain=mycompany", "api-key-file=/home/me/.config/aha/api-key", "default-product=DEMO"]
```

The same with the credential in the environment of the server process:

```yaml
mcpServers:
  aha:
    type: local
    command: ["mcp-server-aha-aql", "stdio", "default-product=DEMO"]
    environment:
      AHA_SUBDOMAIN: mycompany
      AHA_API_KEY: "<the API key>"
```

With the second form the configuration file of the host has a secret.
Protect that file as you protect a key file.

### http mode

```
mcp-server-aha-aql http listen=127.0.0.1:8080 subdomain=mycompany
```

The server starts without a credential. Every HTTP request brings its
own credential in the header `Aha-Api-Key`. Without the option
`subdomain` and without `AHA_SUBDOMAIN`, every request also brings the
account name in the header `Aha-Subdomain`. The server refuses:

- a request with an `Origin` header (status 403);
- a request without a usable `Aha-Api-Key` (status 400);
- a request for another account than the account of the server (status 403).

The server keeps no MCP session and no data of a request after its answer.
It speaks plain HTTP. On an address that is not a loopback address, put a
TLS endpoint in front of the server: every request has a credential. The
server then writes a warning at start.

The package installs the systemd unit `mcp-server-aha-aql.service`, which
starts http mode on `127.0.0.1:8080`.

### Manual mode

AQL writes text in single quotes, so put the statement in double quotes
on a shell:

```
mcp-server-aha-aql query query="SELECT id, name, status FROM features WHERE release = 'DEMO-R-3'"
mcp-server-aha-aql query query=- < statement.aql
mcp-server-aha-aql execute dry-run=true statement="UPDATE features SET status = 'Shipped' WHERE id = 'DEMO-23'"
```

Standard output gets the tool result as JSON text and a line break. On an
error, standard error gets one line that starts with `error: `. With
`dry-run=true`, `execute` checks the statement completely and sends no
write request.

| Exit code | Meaning |
|---|---|
| 0 | Manual mode: the tool returned a result. stdio and http: the server ended normally. |
| 1 | Manual mode: the statement failed. http: the address cannot be bound. |
| 2 | The command line or the configuration is wrong. |

## Tools

| Tool | Parameter | Description |
|---|---|---|
| `query` | `query`: one AQL statement | Reads from Aha! with one SELECT or DESCRIBE statement. It only reads. |
| `execute` | `statement`: one AQL statement | Changes ONE record with one INSERT, UPDATE or DELETE statement. It is not offered when `read-only` is true. Each call writes one log line to standard error. |

The server also offers one MCP prompt, `start` ("How to start with AQL").

Examples of AQL:

```
SELECT key, name FROM products
DESCRIBE features
SELECT id, name, status FROM features WHERE release = 'DEMO-R-3'
SELECT status, COUNT(*) FROM features WHERE product = 'DEMO' GROUP BY status
SELECT f.name, r.name FROM features f JOIN releases r ON f.release = r.id WHERE f.product = 'DEMO'
UPDATE features SET status = 'In design', assigned_to = 'me' WHERE id = 'DEMO-23'
INSERT INTO comments (parent, body) VALUES ('DEMO-23', 'It''s ready.')
```

Entities: products, releases, features, epics, requirements, initiatives,
goals, ideas, comments, users, statuses, me. Custom fields are written
`custom.key`; `DESCRIBE entity` lists them.

## Configuration

Every setting has an option. An option takes precedence over its
environment variable.

| Option | Variable | Value | Default |
|---|---|---|---|
| `subdomain` | `AHA_SUBDOMAIN` | The account name: the part of the address before `.aha.io` | none |
| `api-key-file` | none | The path of a file with the credential. Only its owner may read it (`chmod 600`). Not in http mode | none |
| `default-product` | `AHA_DEFAULT_PRODUCT` | The key, numeric id or name of a product. Examples use its key | none |
| `read-only` | `AHA_READ_ONLY` | `true` or `false`. With `true`, `execute` is not offered | `false` |
| `listen` | none | `host:port` for http mode | `127.0.0.1:8080` |
| `dry-run` | none | `true` or `false`, for `execute` in manual mode | `false` |
| `query` | none | The statement of manual mode `query`, or `-` for standard input | required |
| `statement` | none | The statement of manual mode `execute`, or `-` for standard input | required |

Environment variables:

| Variable | Use |
|---|---|
| `AHA_SUBDOMAIN` | The setting subdomain |
| `AHA_API_KEY` | The credential in stdio mode and manual mode, without `api-key-file`. Not read in http mode |
| `AHA_DEFAULT_PRODUCT` | The setting default_product |
| `AHA_READ_ONLY` | The setting read_only |
| `HTTPS_PROXY`, `https_proxy` | The HTTPS proxy for the connection to Aha! (read by the Go standard library) |
| `NO_PROXY`, `no_proxy` | Hosts that are reached without the proxy |
| `SSL_CERT_FILE`, `SSL_CERT_DIR` | The trust store on Linux |

No other variable changes a setting. The command line has no option that
takes the credential itself, because other users can see the arguments
of a process.

The credential is an Aha! API key or an OAuth2 access token. This version
has no OAuth flow. The server checks the certificate of Aha! against the
trust store of the platform; no setting turns this check off.

## Build

```
make build      # go mod vendor, the libaql check, a static binary (CGO_ENABLED=0)
make test       # the test suite in independent_tests/
make man        # the man page, with pandoc
make install    # binary, man page and systemd unit
make clean
```

The build needs Go 1.25.5 or later. Its direct dependencies are
`github.com/mark3labs/mcp-go` v1.6.0 and `github.com/mge1512/aql/go/aql`
v0.8.0 (libaql).

## License

MIT. See `LICENSE`.
