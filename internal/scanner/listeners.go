package scanner

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"vibe-running-helper/internal/model"
)

type Listener struct {
	PID     int
	Command string
	Ports   []model.Port
}

func ListenTCP() ([]Listener, error) {
	out, err := exec.Command("lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-F", "pcPn").Output()
	if err != nil {
		return nil, err
	}
	listeners := map[int]*Listener{}
	var current *Listener
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 2 {
			continue
		}
		tag, value := line[0], line[1:]
		switch tag {
		case 'p':
			pid, _ := strconv.Atoi(value)
			if pid == 0 {
				current = nil
				continue
			}
			if listeners[pid] == nil {
				listeners[pid] = &Listener{PID: pid}
			}
			current = listeners[pid]
		case 'c':
			if current != nil {
				current.Command = value
			}
		case 'n':
			if current != nil {
				current.Ports = append(current.Ports, parsePort(value))
			}
		}
	}
	var result []Listener
	for _, l := range listeners {
		result = append(result, *l)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].PID < result[j].PID })
	return result, scanner.Err()
}

func ProcessInfo(pids []int) (map[int]model.ProcessInfo, error) {
	result := map[int]model.ProcessInfo{}
	if len(pids) == 0 {
		return result, nil
	}
	args := []string{"-p", joinInts(pids), "-o", "pid=", "-o", "ppid=", "-o", "pgid=", "-o", "user=", "-o", "stat=", "-o", "etime=", "-o", "command="}
	out, err := exec.Command("ps", args...).Output()
	if err != nil {
		return result, err
	}
	parsePS(out, result)
	cwds, _ := ProcessCWD(pids)
	for pid, cwd := range cwds {
		p := result[pid]
		p.CWD = cwd
		result[pid] = p
	}
	return result, nil
}

func GroupProcessInfo(pgids []int) (map[int][]model.ProcessInfo, error) {
	result := map[int][]model.ProcessInfo{}
	if len(pgids) == 0 {
		return result, nil
	}
	args := []string{"-g", joinInts(pgids), "-o", "pid=", "-o", "ppid=", "-o", "pgid=", "-o", "user=", "-o", "stat=", "-o", "etime=", "-o", "command="}
	out, err := exec.Command("ps", args...).Output()
	if err != nil {
		return result, err
	}
	byPID := map[int]model.ProcessInfo{}
	parsePS(out, byPID)
	var pids []int
	for pid := range byPID {
		pids = append(pids, pid)
	}
	cwds, _ := ProcessCWD(pids)
	for pid, cwd := range cwds {
		p := byPID[pid]
		p.CWD = cwd
		byPID[pid] = p
	}
	for _, p := range byPID {
		result[p.PGID] = append(result[p.PGID], p)
	}
	for pgid := range result {
		sort.Slice(result[pgid], func(i, j int) bool {
			return result[pgid][i].PID < result[pgid][j].PID
		})
	}
	return result, nil
}

func ProcessCWD(pids []int) (map[int]string, error) {
	result := map[int]string{}
	if len(pids) == 0 {
		return result, nil
	}
	args := []string{"-nP", "-a", "-p", joinInts(pids), "-d", "cwd", "-Fn"}
	out, err := exec.Command("lsof", args...).Output()
	if err != nil {
		return result, err
	}
	var current int
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case 'p':
			current, _ = strconv.Atoi(line[1:])
		case 'n':
			if current != 0 {
				result[current] = line[1:]
			}
		}
	}
	return result, scanner.Err()
}

func parsePS(out []byte, result map[int]model.ProcessInfo) {
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}
		pid, _ := strconv.Atoi(fields[0])
		ppid, _ := strconv.Atoi(fields[1])
		pgid, _ := strconv.Atoi(fields[2])
		result[pid] = model.ProcessInfo{
			PID:     pid,
			PPID:    ppid,
			PGID:    pgid,
			User:    fields[3],
			Stat:    fields[4],
			Elapsed: fields[5],
			Command: strings.Join(fields[6:], " "),
		}
	}
}

func parsePort(raw string) model.Port {
	p := model.Port{Protocol: "tcp", Raw: raw}
	idx := strings.LastIndex(raw, ":")
	if idx < 0 {
		return p
	}
	host, portText := raw[:idx], raw[idx+1:]
	p.Bind = strings.Trim(host, "[]")
	port, err := strconv.Atoi(strings.TrimSpace(portText))
	if err == nil {
		p.Port = port
	}
	return p
}

func joinInts(values []int) string {
	seen := map[int]bool{}
	var clean []int
	for _, v := range values {
		if v == 0 || seen[v] {
			continue
		}
		seen[v] = true
		clean = append(clean, v)
	}
	sort.Ints(clean)
	parts := make([]string, 0, len(clean))
	for _, v := range clean {
		parts = append(parts, fmt.Sprint(v))
	}
	return strings.Join(parts, ",")
}
