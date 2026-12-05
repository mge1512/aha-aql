---
title: MCP-SERVER-AHA-AQL
section: 1
header: User Commands
footer: mcp-server-aha-aql 0.25.0
date: December 2026
---

<!-- generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd -->

# NAME

mcp-server-aha-aql - MCP server for Aha! with the query language AQL

# SYNOPSIS

**mcp-server-aha-aql stdio** [subdomain=*NAME*] [api-key-file=*PATH*] [default-product=*PRODUCT*] [read-only=true]

**mcp-server-aha-aql http** [listen=*HOST:PORT*] [subdomain=*NAME*] [default-product=*PRODUCT*] [read-only=true]

**mcp-server-aha-aql query** query=*STATEMENT* [subdomain=*NAME*] [api-key-file=*PATH*] [default-product=*PRODUCT*] [read-only=true]

**mcp-server-aha-aql execute** statement=*STATEMENT* [dry-run=true] [subdomain=*NAME*] [api-key-file=*PATH*] [default-product=*PRODUCT*] [read-only=true]

**mcp-server-aha-aql --version**

# DESCRIPTION

**mcp-server-aha-aql** is an MCP (Model Context Protocol) server for the
Aha! product management service. A language model works with Aha! through
AQL, a small SQL dialect, and two tools: **query** reads (SELECT,
DESCRIBE), and **execute** changes one record (INSERT, UPDATE, DELETE).
The server also offers the MCP prompt **start**.

The first word selects the mode:

**stdio**
:   MCP on standard input and output.

**http**
:   MCP on HTTP, POST and GET on /mcp. The default address is
    127.0.0.1:8080. Every request brings its credential in the header
    Aha-Api-Key, and without a configured subdomain its account name in
    the header Aha-Subdomain.

**query**, **execute**
:   Manual mode: one tool call from the command line. The tool result goes
    to standard output; an error goes to standard error as one line that
    starts with "error: ".

# OPTIONS

**subdomain=***NAME*
:   The account name, the part of the address before .aha.io. Variable:
    AHA_SUBDOMAIN.

**api-key-file=***PATH*
:   A file with the credential. Only its owner may read it. Not accepted
    in http mode. Without it the credential comes from AHA_API_KEY.

**default-product=***PRODUCT*
:   The key, numeric id or name of a product; examples use its key.
    Variable: AHA_DEFAULT_PRODUCT.

**read-only=**true|false
:   With true the tool execute is not offered. Variable: AHA_READ_ONLY.

**listen=***HOST:PORT*
:   The address of http mode. Default: 127.0.0.1:8080.

**dry-run=**true|false
:   For **execute** in manual mode: check the statement completely and send
    no write request.

**query=***STATEMENT*, **statement=***STATEMENT*
:   The statement of manual mode, or **-** to read it from standard input.

**--version**
:   Show the version and the SHA-256 of the specification.

# TOOLS

**query** (parameter **query**)
:   Read from Aha! with one AQL statement. Example:
    SELECT id, name, status FROM features WHERE release = 'DEMO-R-3'

**execute** (parameter **statement**)
:   Change ONE record in Aha! with one AQL statement. Example:
    UPDATE features SET status = 'In design' WHERE id = 'DEMO-23'.
    Each call writes one log line to standard error in stdio and http mode.

# ENVIRONMENT

**AHA_SUBDOMAIN**, **AHA_API_KEY**, **AHA_DEFAULT_PRODUCT**, **AHA_READ_ONLY**
:   Settings of the server. An option takes precedence over its variable.
    AHA_API_KEY is not read in http mode.

**HTTPS_PROXY**, **https_proxy**, **NO_PROXY**, **no_proxy**
:   The HTTPS proxy for the connection to Aha!.

**SSL_CERT_FILE**, **SSL_CERT_DIR**
:   The trust store on Linux.

# EXIT STATUS

**0**
:   Manual mode: the tool returned a result. stdio and http: normal end.

**1**
:   Manual mode: the statement failed. http: the address cannot be bound.

**2**
:   The command line or the configuration is wrong.

# FILES

*/usr/lib/systemd/system/mcp-server-aha-aql.service*
:   The systemd unit for http mode on 127.0.0.1:8080.

# SEE ALSO

https://github.com/mge1512/aha-aql
