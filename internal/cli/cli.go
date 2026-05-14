package cli

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"vibe-running-helper/internal/config"
	"vibe-running-helper/internal/control"
	"vibe-running-helper/internal/inventory"
	"vibe-running-helper/internal/model"
	"vibe-running-helper/internal/output"
	"vibe-running-helper/internal/tui"
	"vibe-running-helper/internal/web"
)

func Run(args []string) int {
	if len(args) == 0 {
		return runTUI(nil)
	}
	switch args[0] {
	case "tui":
		return runTUI(args[1:])
	case "list":
		return runList(args[1:])
	case "detail":
		return runDetail(args[1:])
	case "plan-stop":
		return runPlan(args[1:])
	case "stop":
		return runStop(args[1:])
	case "web":
		return runWeb(args[1:])
	case "help", "-h", "--help":
		usage()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", args[0])
		usage()
		return 2
	}
}

func runList(args []string) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	jsonOut := fs.Bool("json", false, "write JSON")
	root := fs.String("root", config.DefaultWorkspaceRoot, "workspace root")
	if parseInterspersed(fs, args) != nil {
		return 2
	}
	snap, err := inventory.Snapshot(config.Config{Roots: []string{*root}})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *jsonOut {
		_ = output.JSON(os.Stdout, snap)
	} else {
		output.ServicesTable(os.Stdout, snap.Services)
	}
	return 0
}

func runDetail(args []string) int {
	fs := flag.NewFlagSet("detail", flag.ContinueOnError)
	jsonOut := fs.Bool("json", false, "write JSON")
	root := fs.String("root", config.DefaultWorkspaceRoot, "workspace root")
	if parseInterspersed(fs, args) != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "detail requires a service index, id, or port")
		return 2
	}
	snap, err := inventory.Snapshot(config.Config{Roots: []string{*root}})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	selector := selectorFromArg(fs.Arg(0))
	svc, ok := inventory.FindService(snap, selector)
	if !ok {
		fmt.Fprintln(os.Stderr, "service not found")
		return 1
	}
	if *jsonOut {
		_ = output.JSON(os.Stdout, svc)
	} else {
		output.ServiceDetail(os.Stdout, svc)
	}
	return 0
}

func runPlan(args []string) int {
	fs := flag.NewFlagSet("plan-stop", flag.ContinueOnError)
	jsonOut := fs.Bool("json", false, "write JSON")
	root := fs.String("root", config.DefaultWorkspaceRoot, "workspace root")
	projectName := fs.String("project", "", "project name or path")
	allDev := fs.Bool("all-dev", false, "target all high-confidence development services")
	force := fs.Bool("force", false, "plan SIGKILL instead of SIGTERM")
	if parseInterspersed(fs, args) != nil {
		return 2
	}
	selector := model.StopSelector{Project: *projectName, AllDev: *allDev, Force: *force}
	if fs.NArg() > 0 {
		selector = selectorFromArg(fs.Arg(0))
		selector.Force = *force
	}
	snap, err := inventory.Snapshot(config.Config{Roots: []string{*root}})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	plan := control.CreatePlan(snap, selector)
	if *jsonOut {
		_ = output.JSON(os.Stdout, plan)
	} else {
		output.StopPlan(os.Stdout, plan)
	}
	return 0
}

func runStop(args []string) int {
	fs := flag.NewFlagSet("stop", flag.ContinueOnError)
	root := fs.String("root", config.DefaultWorkspaceRoot, "workspace root")
	projectName := fs.String("project", "", "project name or path")
	allDev := fs.Bool("all-dev", false, "target all high-confidence development services")
	force := fs.Bool("force", false, "use SIGKILL instead of SIGTERM")
	yes := fs.Bool("yes", false, "execute without interactive confirmation")
	if parseInterspersed(fs, args) != nil {
		return 2
	}
	selector := model.StopSelector{Project: *projectName, AllDev: *allDev, Force: *force}
	if fs.NArg() > 0 {
		selector = selectorFromArg(fs.Arg(0))
		selector.Force = *force
	}
	cfg := config.Config{Roots: []string{*root}}
	snap, err := inventory.Snapshot(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	plan := control.CreatePlan(snap, selector)
	output.StopPlan(os.Stdout, plan)
	if len(plan.Targets) == 0 {
		return 1
	}
	if !*yes {
		fmt.Fprint(os.Stdout, "\nConfirm stop? type yes: ")
		var answer string
		_, _ = fmt.Fscan(os.Stdin, &answer)
		if answer != "yes" {
			fmt.Fprintln(os.Stdout, "cancelled")
			return 0
		}
	}
	result, err := control.Execute(plan, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	_ = output.JSON(os.Stdout, result)
	return 0
}

func runTUI(args []string) int {
	fs := flag.NewFlagSet("tui", flag.ContinueOnError)
	root := fs.String("root", config.DefaultWorkspaceRoot, "workspace root")
	autoRefresh := fs.Bool("auto-refresh", false, "replace stale TUI snapshots when it is safe")
	if parseInterspersed(fs, args) != nil {
		return 2
	}
	if err := tui.Run(config.Config{Roots: []string{*root}, TUIAutoRefresh: *autoRefresh}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func runWeb(args []string) int {
	fs := flag.NewFlagSet("web", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:0", "listen address")
	root := fs.String("root", config.DefaultWorkspaceRoot, "workspace root")
	if parseInterspersed(fs, args) != nil {
		return 2
	}
	if err := web.Run(*addr, config.Config{Roots: []string{*root}}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func selectorFromArg(arg string) model.StopSelector {
	arg = strings.TrimSpace(arg)
	if strings.HasPrefix(arg, ":") {
		port, _ := strconv.Atoi(strings.TrimPrefix(arg, ":"))
		return model.StopSelector{Port: port}
	}
	if n, err := strconv.Atoi(arg); err == nil {
		return model.StopSelector{Index: n}
	}
	return model.StopSelector{ServiceID: arg}
}

func parseInterspersed(fs *flag.FlagSet, args []string) error {
	flagArgs, positional := splitFlagArgs(fs, args)
	return fs.Parse(append(flagArgs, positional...))
}

func splitFlagArgs(fs *flag.FlagSet, args []string) ([]string, []string) {
	var flagArgs []string
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			positional = append(positional, arg)
			continue
		}
		flagArgs = append(flagArgs, arg)
		name := flagName(arg)
		flagDef := fs.Lookup(name)
		if flagDef == nil || strings.Contains(arg, "=") || isBoolFlag(flagDef) {
			continue
		}
		if i+1 < len(args) {
			flagArgs = append(flagArgs, args[i+1])
			i++
		}
	}
	return flagArgs, positional
}

func flagName(arg string) string {
	name := strings.TrimLeft(arg, "-")
	if idx := strings.Index(name, "="); idx >= 0 {
		name = name[:idx]
	}
	return name
}

func isBoolFlag(flagDef *flag.Flag) bool {
	type boolFlag interface {
		IsBoolFlag() bool
	}
	value, ok := flagDef.Value.(boolFlag)
	return ok && value.IsBoolFlag()
}

func usage() {
	fmt.Fprintln(os.Stdout, `vibe-running-helper

Usage:
  vibe-running-helper                  Start TUI
  vibe-running-helper tui              Start TUI
  vibe-running-helper list [--json]
  vibe-running-helper detail <index|id|:port> [--json]
  vibe-running-helper plan-stop <index|id|:port> [--json]
  vibe-running-helper plan-stop --project <name>
  vibe-running-helper plan-stop --all-dev
  vibe-running-helper stop <index|id|:port> [--yes] [--force]
  vibe-running-helper web              Start local Web placeholder`)
}
