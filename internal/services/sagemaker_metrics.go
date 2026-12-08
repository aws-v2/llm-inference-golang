package service

import (
	"encoding/json"
	"log"
	"math"
	"time"

	model "llm-inference-service/internal/domain/models"
	"llm-inference-service/internal/metrics"
)

// ROUND_POLICY_MINIMUM and ROUND_POLICY_CEILING describe a documented metering policy:
// billed training seconds are rounded up and a positive execution window always bills at least one second.
const (
	SageMakerRoundPolicyMinimum int64 = 1
)

func DropSageMakerMetric(reason string) {
	log.Printf("[SageMakerMetrics] dropped reason=%s", reason)
	metrics.SageMakerMetricsDropped.WithLabelValues(reason).Inc()
}

func finiteNonNegative(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0
}

func optionalFiniteFloat(value *float64) *float64 {
	if value == nil || !finiteNonNegative(*value) {
		return nil
	}
	v := *value
	return &v
}

func optionalFiniteInt64(value *int64) *int64 {
	if value == nil || *value < 0 {
		return nil
	}
	v := *value
	return &v
}

func CalculateSageMakerBilledSeconds(execS, durationS, cpElapsedS float64, maxRuntimeSeconds *int64) int64 {
	effective := execS
	if durationS < effective {
		effective = durationS
	}
	if cpElapsedS < effective {
		effective = cpElapsedS
	}
	if maxRuntimeSeconds != nil {
		maxBound := float64(*maxRuntimeSeconds) + 1
		if maxBound < effective {
			effective = maxBound
		}
	}
	if effective < float64(SageMakerRoundPolicyMinimum) {
		return SageMakerRoundPolicyMinimum
	}
	return int64(math.Ceil(effective))
}

func (s *TrainingService) IngestSageMakerMetrics(req model.VMReportStatus, routeStep, callerOwnerID, callerAPIKey string) {
	receivedAt := time.Now().UTC()
	if req.Metrics == nil {
		DropSageMakerMetric("missing_metrics")
		return
	}
	m := req.Metrics
	if m.SchemaVersion != 1 {
		DropSageMakerMetric("invalid_schema")
		return
	}
	if m.RunID != req.RunID || m.Step != routeStep || m.EventID != m.RunID+":"+m.Step+":"+m.StepRunID {
		DropSageMakerMetric("id_mismatch")
		return
	}

	record, err := s.repo.GetSageMakerRunRecord(req.RunID)
	if err != nil {
		log.Printf("[SageMakerMetrics] failed to load run")
		metrics.SageMakerBillingPublishFailures.Inc()
		return
	}
	if record == nil {
		DropSageMakerMetric("unknown_run")
		return
	}
	if callerOwnerID != record.OwnerID && callerAPIKey != record.APIKey {
		DropSageMakerMetric("unauthorized")
		return
	}
	if m.Isolation != "full" {
		DropSageMakerMetric("degraded_isolation")
		return
	}

	validOutcomes := map[string]bool{}
	switch m.Step {
	case "ingest", "validate", "deploy":
		validOutcomes["success"] = true
		validOutcomes["failed"] = true
	case "train":
		validOutcomes["success"] = true
		validOutcomes["failed"] = true
		validOutcomes["timeout"] = true
		validOutcomes["oom"] = true
		validOutcomes["not_started"] = true
	default:
		validOutcomes = nil
	}
	if validOutcomes == nil || !validOutcomes[m.Outcome] {
		DropSageMakerMetric("invalid_values")
		return
	}
	if m.Outcome == "not_started" {
		return
	}
	if !finiteNonNegative(m.DurationS) {
		DropSageMakerMetric("invalid_values")
		return
	}
	if m.ExecS != nil && (!finiteNonNegative(*m.ExecS) || *m.ExecS > m.DurationS) {
		DropSageMakerMetric("invalid_values")
		return
	}

	job, err := s.repo.GetPipelineJobByRunAndStep(req.RunID, routeStep)
	if err != nil {
		log.Printf("[SageMakerMetrics] failed to load step record")
		metrics.SageMakerBillingPublishFailures.Inc()
		return
	}

	billed := int64(0)
	var execCopy *float64
	if m.Step == "train" {
		exec := 0.0
		if m.ExecS != nil {
			exec = *m.ExecS
		}
		cpElapsed := 0.0
		if job != nil && job.StartedAt != nil {
			cpElapsed = receivedAt.Sub(*job.StartedAt).Seconds()
			if cpElapsed < 0 {
				cpElapsed = 0
			}
		}
		originalExec := exec
		billed = CalculateSageMakerBilledSeconds(exec, m.DurationS, cpElapsed, record.MaxRuntimeSeconds)
		if (m.ExecS != nil && *m.ExecS > m.DurationS) ||
			(m.ExecS != nil && cpElapsed < *m.ExecS) ||
			(record.MaxRuntimeSeconds != nil && originalExec > float64(*record.MaxRuntimeSeconds)+1) {
			metrics.SageMakerMetricsDropped.WithLabelValues("exec_exceeds_bound").Inc()
		}
		execCopy = optionalFiniteFloat(&exec)
	}

	event := model.SageMakerUsageMetrics{
		EventID:          m.EventID,
		OwnerID:          record.OwnerID,
		RunID:            m.RunID,
		JobID:            record.JobID,
		Step:             m.Step,
		Outcome:          m.Outcome,
		ReceivedAt:       receivedAt,
		InstanceClass:    record.InstanceClass,
		VCPUs:            record.VCPUs,
		MemMiB:           record.MemMiB,
		BilledSeconds:    billed,
		RuntimeDurationS: m.DurationS,
		RuntimeExecS:     execCopy,
		PrepareS:         optionalFiniteFloat(m.PrepareS),
		CPUS:             optionalFiniteFloat(m.CPUS),
		PeakMemMiB:       optionalFiniteFloat(m.PeakMemMiB),
		ExitCode:         m.ExitCode,
		OutputBytes:      m.OutputBytes,
		Files:            m.Files,
		BytesIn:          m.BytesIn,
		BytesOut:         m.BytesOut,
		RuntimeVersion:   m.RuntimeVersion,
	}
	if event.ExitCode != nil && *event.ExitCode < 0 {
		event.ExitCode = nil
	}
	if event.OutputBytes != nil && *event.OutputBytes < 0 {
		event.OutputBytes = nil
	}
	if event.Files != nil && *event.Files < 0 {
		event.Files = nil
	}
	if event.BytesIn != nil && *event.BytesIn < 0 {
		event.BytesIn = nil
	}
	if event.BytesOut != nil && *event.BytesOut < 0 {
		event.BytesOut = nil
	}

	envelope := map[string]interface{}{
		"code":    "SAGEMAKER_USAGE_METRICS",
		"message": "SageMaker usage metrics",
		"data":    event,
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		log.Printf("[SageMakerMetrics] envelope marshal failed")
		metrics.SageMakerBillingPublishFailures.Inc()
		return
	}
	inserted, err := s.repo.InsertSageMakerUsageOutbox(m.EventID, s.natsPrefix+".billing.sagemaker.metrics", payload)
	if err != nil {
		log.Printf("[SageMakerMetrics] outbox insert failed")
		metrics.SageMakerBillingPublishFailures.Inc()
		return
	}
	if !inserted {
		return
	}
	metrics.SageMakerSteps.WithLabelValues(m.Step, m.Outcome).Inc()
	metrics.SageMakerStepDuration.WithLabelValues(m.Step).Observe(m.DurationS)
	if m.Step == "train" {
		metrics.SageMakerTrainBilledSeconds.Add(float64(billed))
	}
}

func (s *TrainingService) StartSageMakerOutboxRelay() {
	ticker := time.NewTicker(5 * time.Second)
	go func() {
		defer ticker.Stop()
		for range ticker.C {
			rows, err := s.repo.GetPendingSageMakerUsageOutbox(100)
			if err != nil {
				continue
			}
			if s.nc == nil {
				continue
			}
			for _, row := range rows {
				if err := s.nc.Publisher.PublishJetStreamFullSubject(row.Subject, row.Payload); err != nil {
					metrics.SageMakerBillingPublishFailures.Inc()
					continue
				}
				if err := s.repo.MarkSageMakerUsageOutboxDelivered(row.EventID); err != nil {
					metrics.SageMakerBillingPublishFailures.Inc()
				}
			}
		}
	}()
}
