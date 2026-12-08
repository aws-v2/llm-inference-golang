package model

import "time"

type VMReportStatus struct {
	RunID    string            `json:"run_id"`
	Step     string            `json:"step"`
	Status   string            `json:"status"`
	Duration float64           `json:"duration_seconds"`
	Metrics  *SageMakerMetrics `json:"metrics,omitempty"`
}

type SageMakerMetrics struct {
	SchemaVersion  int      `json:"schema_version"`
	RuntimeVersion string   `json:"runtime_version"`
	EventID        string   `json:"event_id"`
	RunID          string   `json:"run_id"`
	Step           string   `json:"step"`
	StepRunID      string   `json:"step_run_id"`
	Outcome        string   `json:"outcome"`
	StartedAt      string   `json:"started_at"`
	DurationS      float64  `json:"duration_s"`
	Isolation      string   `json:"isolation"`
	PrepareS       *float64 `json:"prepare_s,omitempty"`
	ExecS          *float64 `json:"exec_s,omitempty"`
	CPUS           *float64 `json:"cpu_s,omitempty"`
	PeakMemMiB     *float64 `json:"peak_mem_mib,omitempty"`
	ExitCode       *int     `json:"exit_code,omitempty"`
	OutputBytes    *int64   `json:"output_bytes,omitempty"`
	Files          *int     `json:"files,omitempty"`
	BytesIn        *int64   `json:"bytes_in,omitempty"`
	BytesOut       *int64   `json:"bytes_out,omitempty"`
}

type SageMakerUsageMetrics struct {
	EventID          string    `json:"event_id"`
	OwnerID          string    `json:"owner_id"`
	RunID            string    `json:"run_id"`
	JobID            string    `json:"job_id"`
	Step             string    `json:"step"`
	Outcome          string    `json:"outcome"`
	ReceivedAt       time.Time `json:"received_at"`
	InstanceClass    string    `json:"instance_class"`
	VCPUs            int       `json:"vcpus"`
	MemMiB           int       `json:"mem_mib"`
	BilledSeconds    int64     `json:"billed_seconds"`
	RuntimeDurationS float64   `json:"runtime_duration_s"`
	RuntimeExecS     *float64  `json:"runtime_exec_s,omitempty"`
	PrepareS         *float64  `json:"prepare_s,omitempty"`
	CPUS             *float64  `json:"cpu_s,omitempty"`
	PeakMemMiB       *float64  `json:"peak_mem_mib,omitempty"`
	ExitCode         *int      `json:"exit_code,omitempty"`
	OutputBytes      *int64    `json:"output_bytes,omitempty"`
	Files            *int      `json:"files,omitempty"`
	BytesIn          *int64    `json:"bytes_in,omitempty"`
	BytesOut         *int64    `json:"bytes_out,omitempty"`
	RuntimeVersion   string    `json:"runtime_version"`
}

type Artifact struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type OrchestratorData struct {
	RunID           string     `json:"run_id"`
	StepRunID       string     `json:"step_run_id"`
	BaseModel       Artifact   `json:"base_model"`
	TrainingFiles   []Artifact `json:"training_data"`
	ValidationFiles []Artifact `json:"validation_data"`
	CodeFiles       []Artifact `json:"code"`
	ControlPlane    string     `json:"control_plane"`
	ApiKey          string     `json:"api_key"`
}
