package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"vibe-running-helper/internal/model"
)

func JSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func ServicesTable(w io.Writer, services []model.ServiceRecord) {
	fmt.Fprintf(w, "%-4s %-44s %-7s %-18s %-7s %-16s %s\n", "#", "SERVICE", "PORT", "PROJECT", "SCORE", "STATE", "AGE")
	fmt.Fprintf(w, "%s\n", strings.Repeat("-", 104))
	for _, svc := range services {
		project := "-"
		if svc.Project != nil {
			project = svc.Project.Name
		}
		fmt.Fprintf(w, "%-4d %-44s %-7d %-18s %-7d %-16s %s\n",
			svc.Index,
			trunc(svc.Identity, 44),
			svc.PrimaryPort,
			trunc(project, 18),
			svc.Confidence,
			svc.Classification,
			svc.Process.Elapsed,
		)
	}
}

func ServiceDetail(w io.Writer, svc model.ServiceRecord) {
	fmt.Fprintf(w, "Service: %s\n", svc.Identity)
	fmt.Fprintf(w, "ID:      %s\n", svc.ID)
	fmt.Fprintf(w, "State:   %s (%d)\n", svc.Classification, svc.Confidence)
	fmt.Fprintf(w, "Runtime: %s\n", empty(svc.Runtime))
	fmt.Fprintf(w, "Kind:    %s\n", empty(svc.Framework))
	if svc.Project != nil {
		fmt.Fprintf(w, "Project: %s\n", svc.Project.Root)
	}
	fmt.Fprintf(w, "PID:     %d\n", svc.Process.PID)
	fmt.Fprintf(w, "PGID:    %d\n", svc.Process.PGID)
	fmt.Fprintf(w, "CWD:     %s\n", empty(svc.Process.CWD))
	fmt.Fprintf(w, "Command: %s\n", empty(svc.Process.Command))
	fmt.Fprintf(w, "Ports:   %s\n", ports(svc.Ports))
	if svc.Recovery != nil && svc.Recovery.Available {
		fmt.Fprintf(w, "Recover: cd %s && %s\n", svc.Recovery.CWD, svc.Recovery.Command)
	}
	if len(svc.Processes) > 0 {
		fmt.Fprintln(w, "\nProcess group:")
		for _, p := range svc.Processes {
			fmt.Fprintf(w, "  %-7d ppid=%-7d pgid=%-7d %s\n", p.PID, p.PPID, p.PGID, trunc(p.Command, 120))
		}
	}
	fmt.Fprintln(w, "\nEvidence:")
	for _, ev := range svc.Evidence {
		fmt.Fprintf(w, "  + %-15s %-14s %-18s %s\n", ev.Kind, ev.Source, ev.Key, ev.Value)
	}
}

func StopPlan(w io.Writer, plan model.StopPlan) {
	fmt.Fprintf(w, "Stop plan: %s\n", plan.ID)
	fmt.Fprintf(w, "Signal:    %s\n", plan.Signal)
	if len(plan.Targets) == 0 {
		fmt.Fprintln(w, "Targets:   none")
	}
	for _, target := range plan.Targets {
		fmt.Fprintf(w, "\nTarget: %s\n", target.Identity)
		fmt.Fprintf(w, "  kind:    %s\n", target.TargetKind)
		if target.PGID != 0 {
			fmt.Fprintf(w, "  pgid:    %d\n", target.PGID)
		}
		if target.PID != 0 {
			fmt.Fprintf(w, "  pid:     %d\n", target.PID)
		}
		fmt.Fprintf(w, "  ports:   %s\n", ports(target.PortsExpected))
		if target.Recovery != nil && target.Recovery.Available {
			fmt.Fprintf(w, "  recover: cd %s && %s\n", target.Recovery.CWD, target.Recovery.Command)
		} else {
			fmt.Fprintln(w, "  recover: unavailable")
		}
		if len(target.Warnings) > 0 {
			fmt.Fprintf(w, "  warnings: %s\n", strings.Join(target.Warnings, "; "))
		}
	}
	for _, skip := range plan.Skipped {
		fmt.Fprintf(w, "\nSkipped: %s (%s)\n", skip.Identity, skip.Reason)
	}
}

func ports(ports []model.Port) string {
	if len(ports) == 0 {
		return "-"
	}
	var parts []string
	for _, p := range ports {
		if p.Raw != "" {
			parts = append(parts, p.Raw)
		} else {
			parts = append(parts, fmt.Sprintf("%s:%d", p.Bind, p.Port))
		}
	}
	return strings.Join(parts, ", ")
}

func empty(value string) string {
	if value == "" {
		return "-"
	}
	return value
}

func trunc(value string, max int) string {
	if len(value) <= max {
		return value
	}
	if max <= 1 {
		return value[:max]
	}
	return value[:max-3] + "..."
}
