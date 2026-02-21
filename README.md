# dgraphcli

A command-line tool for interacting with [Dgraph](https://dgraph.io/) databases, providing convenient management operations beyond what the default tooling offers.

## Overview

`dgraphcli` connects to Dgraph's Alpha admin endpoint and exposes commands for managing namespaces and users in a multi-tenant Dgraph cluster.

## Features

- Create a namespace and a scoped user in a single command
- Automatically records created tenants (namespace ID, user, password) to a CSV file

## Configuration

Copy the example config and adjust values for your environment:

```sh
cp config.example.yaml config.yaml
```

```yaml
dgraph:
  alpha_endpoint: http://localhost:8080/admin  # Dgraph Alpha admin endpoint
  guardian_user: groot                          # Guardian (admin) username
  guardian_password: password                   # Guardian password
  output_csv: tenants.csv                       # CSV file to record created tenants
```

The config file is loaded from `./config.yaml` by default. Use `--config` to specify a different path.

## Usage

```sh
dgraphcli [--config path/to/config.yaml] <command> [args]
```

### create-tenant

Creates a new namespace and a user belonging to it, then appends a record to the output CSV.

```sh
dgraphcli create-tenant <user> <password>
```

**Example:**

```sh
dgraphcli create-tenant alice secret123
```

**What it does internally:**

1. Logs in as the guardian user against the default namespace
2. Creates a new namespace — receives a `namespaceId`
3. Logs in as the guardian user into the new namespace to obtain a namespace-scoped token
4. Creates the user with the given password inside that namespace
5. Appends a row to the configured CSV file

**CSV output format** (`tenants.csv`):

```
namespace_id,user,password
1,alice,secret123
```

The file is created automatically with a header row on first use. Subsequent runs append rows.

## Project Structure

```
cmd/dgraphcli/
  main.go             — entry point
  root.go             — root command, --config flag, Viper initialisation
  create_tenant.go    — create-tenant command (struct-based)
internal/dgraph/
  client.go           — Dgraph HTTP/GraphQL client (Login, LoginToNamespace, CreateNamespace, CreateUser)
config.example.yaml   — example configuration file
```

## Requirements

- Go 1.21+
- A running Dgraph cluster with Alpha accessible (default port `8080`)

## Build

```sh
git clone git@github.com:vibros68/dgraphcli.git
cd dgraphcli
go build ./cmd/dgraphcli
```

## License

MIT
