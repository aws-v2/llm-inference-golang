# SageMaker VM report and usage metrics

The existing `POST /api/v1/llm/vm/report-status/{step}` route accepts the legacy report
fields (`run_id`, `step`, `status`, `duration_seconds`) and an optional `metrics` block.
The `{step}` route segment is authoritative. Old runtimes may omit `metrics` and are handled
unchanged. Runtime HTTP response bodies are also inspected by the control plane, and metrics
from both delivery channels use the same `event_id` for outbox deduplication.

Runtime step requests include a newly generated `step_run_id`. The same value is reused by the
runtime while retrying one execution. `/train` may include `max_runtime_seconds` and
`memory_limit_mib` only when already stored in the job record. An HTTP 429
`{"detail":{"error":"training already running"}}` is treated as busy, not as failure or usage.
VM reports are authenticated by matching `X-Api-Key` to the API key stored with the run's job.
Client-supplied `X-User-Id`, `X-User-Role`, and `X-Auth-Method` are not used for ownership or
metric attribution.

The metrics block requires `schema_version: 1`, matching `run_id`, `step`, and
`step_run_id`/`event_id`, and isolation `"full"`. Valid values and numbers are enforced;
degraded isolation and invalid values are dropped. Informational negative or non-finite values
are converted to null. Train `exec_s` is clamped to step duration, control-plane elapsed time,
and `max_runtime_seconds + 1` when configured. The clamped effective seconds are rounded up
with `math.Ceil` and have a minimum of 1 second. These constants are the metering policy.

One billing event is inserted into `sagemaker_usage_outbox` with a unique `event_id`. The relay
publishes the common `{code,message,data}` envelope to
`<NATS_PREFIX>.billing.sagemaker.metrics` and marks the row delivered only after the JetStream
acknowledgement. It does not publish on a per-run retry, and publish/status failures never
change the report-status response. Step ownership and VM details come from control-plane
records, not the runtime payload.

Prometheus metrics:

- `sagemaker_steps_total{step,outcome}`
- `sagemaker_train_billed_seconds_total`
- `sagemaker_step_duration_seconds{step}`
- `sagemaker_metrics_dropped_total{reason}`
- `sagemaker_billing_publish_failures_total`