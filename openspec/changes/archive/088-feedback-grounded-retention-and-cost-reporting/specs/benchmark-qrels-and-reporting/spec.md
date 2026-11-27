## ADDED Requirements

### Requirement: Reports include bounded token-cost metrics

Benchmark reports SHALL include aggregate token-cost metrics — prompt token
count, completion token count, and total token count — for each strategy
comparison whenever the run's provider telemetry supplies token usage, and
SHALL report the metrics as unavailable rather than zero when telemetry is
absent. Token-cost aggregates MUST follow the same determinism, provenance,
and strategy-alignment rules as existing latency metrics and MUST NOT introduce
query-level or provider payload content into public report fields.

#### Scenario: Provider telemetry supplies token usage

- **WHEN** a benchmark run records token usage per retrieval or assembly call
  in its provider telemetry
- **THEN** the report presents aligned prompt, completion, and total token
  aggregates by strategy, top-k, dataset identity, and run mode alongside the
  existing latency metrics

#### Scenario: Token telemetry is absent

- **WHEN** a benchmark run has no token usage telemetry available
- **THEN** the report marks token-cost metrics explicitly unavailable without
  treating the absence as a zero-cost result

#### Scenario: Repeated run keeps token aggregates stable

- **WHEN** the same evaluation with identical inputs and seed is replayed
- **THEN** the token-cost aggregates appear with the same values and ordering
  as the first run, consistent with existing determinism requirements
