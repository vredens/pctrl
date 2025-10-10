# Process Controller

## Overview

This package aims to provide an easy way to enable process registry and control in a centralized management system. It uses the [Process Manager](https://github.com/vredens/go-procman) for managing the actual go routines running the actual services but provides mechanisms for remote controlling the OS process without interacting with the orchestrator.

## How it works

For now, this uses Redis for registering and controlling distributed services. This is so we have some form of pausing or stopping running services or prevent new services from starting.

It also provides a WebService which replies to health checks with success. This differs from a readiness check.

This makes use of environment variables to configure the process.

### Redis Connector

This is the default connector and uses the following environment variables

  * PCTRL_REDIS_KEY_PREFIX: to prefix each key created, we recomend something like `pctrl:<env>` (e.g.: `pctrl:prd`), it defaults to `pctrl:`.
  * PCTRL_REDIS_ADDR: defaults to `127.0.0.1:6379`, you should always set this variable
  * PCTRL_REDIS_PASS: defaults to no password
  * PCTRL_REDIS_DB: defaults to database 7 to avoid clashing with other applications using default database 0

### No connector

If no configuration for one of the connectors is provided, it will use a memory based connector. This is useful for testing or development purposes.

## Quick Start

Check the [examples](./example_test.go)
