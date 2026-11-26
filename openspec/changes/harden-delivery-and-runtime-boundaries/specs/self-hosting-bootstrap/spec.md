## ADDED Requirements

### Requirement: Container builds expose identity, target platform, and health

The container build SHALL accept target OS/architecture and build identity
arguments, inject the identity into the binary so `/version` reports the built
service version, commit, and timestamp, and default safely when arguments are
absent. It MUST build for the requested platform without editing the Dockerfile.
The runtime image SHALL expose an HTTP health probe against the unauthenticated
liveness endpoint and SHALL fail the probe when the process cannot serve it.
Compose or deployment assets that run non-HTTP modes MUST disable the HTTP probe
for those services. Build and probe behavior MUST be documented.

#### Scenario: Operator builds a tagged image

- **WHEN** an operator supplies version, commit, and timestamp build arguments
- **THEN** the resulting binary reports those values from `/version` and the
  image carries matching labels

#### Scenario: Operator builds for another architecture

- **WHEN** an operator supplies a target OS and architecture
- **THEN** the build produces a binary for that platform and does not silently
  fall back to `linux/amd64`

#### Scenario: API container becomes unhealthy

- **WHEN** the API process stops serving its liveness endpoint
- **THEN** the container health probe reports unhealthy without requiring admin
  credentials

#### Scenario: Worker or scheduler container runs without HTTP

- **WHEN** compose starts the worker or scheduler service from the same image
- **THEN** the HTTP probe is disabled for that service and does not mark the
  container unhealthy for not binding the API port