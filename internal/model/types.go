package model

import "time"

type EvidenceKind string

const (
	EvidenceFact           EvidenceKind = "fact"
	EvidenceCorrelatedFact EvidenceKind = "correlated_fact"
	EvidenceInference      EvidenceKind = "inference"
	EvidenceHint           EvidenceKind = "hint"
	EvidenceWarning        EvidenceKind = "warning"
)

type Classification string

const (
	ClassificationDevelopment Classification = "development"
	ClassificationWarn        Classification = "development-warn"
	ClassificationUnknown     Classification = "unknown"
	ClassificationProtected   Classification = "protected"
	ClassificationSelf        Classification = "self"
)

type InventorySnapshot struct {
	ID        string          `json:"id"`
	ScannedAt time.Time       `json:"scannedAt"`
	Roots     []string        `json:"roots"`
	Projects  []ProjectRecord `json:"projects"`
	Services  []ServiceRecord `json:"services"`
}

type ServiceRecord struct {
	ID                 string              `json:"id"`
	Index              int                 `json:"index"`
	Identity           string              `json:"identity"`
	Runtime            string              `json:"runtime,omitempty"`
	Framework          string              `json:"framework,omitempty"`
	Classification     Classification      `json:"classification"`
	Confidence         int                 `json:"confidence"`
	StopEligible       bool                `json:"stopEligible"`
	PrimaryPort        int                 `json:"primaryPort,omitempty"`
	Ports              []Port              `json:"ports"`
	Process            ProcessInfo         `json:"process"`
	Processes          []ProcessInfo       `json:"processes,omitempty"`
	Project            *ProjectRef         `json:"project,omitempty"`
	LaunchIntent       *LaunchIntent       `json:"launchIntent,omitempty"`
	Recovery           *RecoveryHint       `json:"recovery,omitempty"`
	Evidence           []EvidenceItem      `json:"evidence"`
	Explanation        *ServiceExplanation `json:"explanation,omitempty"`
	Warnings           []string            `json:"warnings,omitempty"`
	CommandFingerprint string              `json:"commandFingerprint"`
}

type ProjectRecord struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Root            string          `json:"root"`
	WorkspaceGroup  string          `json:"workspaceGroup"`
	HasGit          bool            `json:"hasGit"`
	HasOpenSpec     bool            `json:"hasOpenSpec"`
	HasClaude       bool            `json:"hasClaude"`
	HasCodex        bool            `json:"hasCodex"`
	OpenSpec        OpenSpecSummary `json:"openSpec"`
	MetadataSources []string        `json:"metadataSources,omitempty"`
	RuntimeServices []string        `json:"runtimeServices,omitempty"`
}

type ProjectRef struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Root           string `json:"root"`
	RelativeCWD    string `json:"relativeCwd,omitempty"`
	WorkspaceGroup string `json:"workspaceGroup,omitempty"`
}

type OpenSpecSummary struct {
	Available     bool     `json:"available"`
	ActiveChanges []string `json:"activeChanges,omitempty"`
	Specs         []string `json:"specs,omitempty"`
	ArchivedCount int      `json:"archivedCount,omitempty"`
}

type Port struct {
	Bind     string `json:"bind"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	Raw      string `json:"raw,omitempty"`
}

type ProcessInfo struct {
	PID     int    `json:"pid"`
	PPID    int    `json:"ppid,omitempty"`
	PGID    int    `json:"pgid,omitempty"`
	User    string `json:"user,omitempty"`
	Stat    string `json:"stat,omitempty"`
	Elapsed string `json:"elapsed,omitempty"`
	Command string `json:"command,omitempty"`
	CWD     string `json:"cwd,omitempty"`
}

type EvidenceItem struct {
	Kind        EvidenceKind `json:"kind"`
	Source      string       `json:"source"`
	Key         string       `json:"key"`
	Value       string       `json:"value"`
	Confidence  int          `json:"confidence"`
	Explanation string       `json:"explanation,omitempty"`
}

type CueSeverity string

const (
	CueSeverityInfo    CueSeverity = "info"
	CueSeverityReview  CueSeverity = "review"
	CueSeverityBlocked CueSeverity = "blocked"
)

type ServiceExplanation struct {
	Summary  string        `json:"summary,omitempty"`
	Supports []EvidenceCue `json:"supports,omitempty"`
	Cautions []EvidenceCue `json:"cautions,omitempty"`
	Impact   []EvidenceCue `json:"impact,omitempty"`
	Recovery []EvidenceCue `json:"recovery,omitempty"`
	Actions  []ActionCue   `json:"actions,omitempty"`
	RawCount int           `json:"rawCount"`
}

type EvidenceCue struct {
	Severity   CueSeverity `json:"severity,omitempty"`
	Label      string      `json:"label"`
	Detail     string      `json:"detail,omitempty"`
	SourceKeys []string    `json:"sourceKeys,omitempty"`
}

type ActionCue struct {
	ID       string      `json:"id"`
	Label    string      `json:"label"`
	Detail   string      `json:"detail,omitempty"`
	Severity CueSeverity `json:"severity,omitempty"`
}

type LaunchIntent struct {
	Kind    string `json:"kind"`
	Command string `json:"command"`
	CWD     string `json:"cwd,omitempty"`
}

type RecoveryHint struct {
	Available bool   `json:"available"`
	CWD       string `json:"cwd,omitempty"`
	Command   string `json:"command,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type StopSelector struct {
	ServiceID  string
	ServiceIDs []string
	Index      int
	Port       int
	Project    string
	AllDev     bool
	Force      bool
}

type StopPlan struct {
	ID              string       `json:"id"`
	SnapshotID      string       `json:"snapshotId"`
	CreatedAt       time.Time    `json:"createdAt"`
	Signal          string       `json:"signal"`
	Targets         []StopTarget `json:"targets"`
	Skipped         []PlanSkip   `json:"skipped,omitempty"`
	Warnings        []string     `json:"warnings,omitempty"`
	RequiresForce   bool         `json:"requiresForce"`
	RequiresConfirm bool         `json:"requiresConfirm"`
}

type StopTarget struct {
	ServiceID          string              `json:"serviceId"`
	Identity           string              `json:"identity"`
	TargetKind         string              `json:"targetKind"`
	PID                int                 `json:"pid,omitempty"`
	PGID               int                 `json:"pgid,omitempty"`
	Signal             string              `json:"signal"`
	ProjectRoot        string              `json:"projectRoot,omitempty"`
	CommandFingerprint string              `json:"commandFingerprint"`
	PortsExpected      []Port              `json:"portsExpected,omitempty"`
	Processes          []ProcessInfo       `json:"processes,omitempty"`
	Warnings           []string            `json:"warnings,omitempty"`
	Recovery           *RecoveryHint       `json:"recovery,omitempty"`
	Explanation        *ServiceExplanation `json:"explanation,omitempty"`
}

type PlanSkip struct {
	ServiceID string `json:"serviceId,omitempty"`
	Identity  string `json:"identity,omitempty"`
	Reason    string `json:"reason"`
}

type StopResult struct {
	PlanID     string         `json:"planId"`
	StartedAt  time.Time      `json:"startedAt"`
	FinishedAt time.Time      `json:"finishedAt"`
	Targets    []TargetResult `json:"targets"`
}

type TargetResult struct {
	ServiceID string `json:"serviceId"`
	Identity  string `json:"identity"`
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
}
