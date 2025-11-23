# Change: Add Taskfile Support for Development Workflows

## Why
Developers currently need to remember and type multiple commands for common development tasks (building, running, docker-compose operations). A Taskfile.yml will provide a consistent, discoverable interface for these operations, reducing cognitive load and making the project more approachable for new contributors.

## What Changes
- Add Taskfile.yml with tasks for building and running the Go server locally
- Add task for running full docker-compose stack
- Add task for running only PostgreSQL from docker-compose
- Document Task as a development dependency

## Impact
- Affected specs: `development-environment`
- Affected code: New file `Taskfile.yml` (no code changes)
- Dependencies: Task tool (https://taskfile.dev) must be installed by developers

