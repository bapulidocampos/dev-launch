package core

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"syscall"
)

type ServiceStatus string

const (
	StatusStopped ServiceStatus = "stopped"
	StatusRunning ServiceStatus = "running"
	StatusError   ServiceStatus = "error"
)

type RunningProcess struct {
	cmd         *exec.Cmd
	PID         int
	Status      ServiceStatus
	mu          sync.Mutex
	logs        []string
	subscribers map[chan string]struct{}
}

func (rp *RunningProcess) appendLog(line string) {
	rp.mu.Lock()
	defer rp.mu.Unlock()
	if len(rp.logs) >= 500 {
		rp.logs = rp.logs[1:]
	}
	rp.logs = append(rp.logs, line)
	for ch := range rp.subscribers {
		select {
		case ch <- line:
		default:
		}
	}
}

func (rp *RunningProcess) Logs() []string {
	rp.mu.Lock()
	defer rp.mu.Unlock()
	out := make([]string, len(rp.logs))
	copy(out, rp.logs)
	return out
}

func (rp *RunningProcess) Subscribe() chan string {
	ch := make(chan string, 256)
	rp.mu.Lock()
	rp.subscribers[ch] = struct{}{}
	rp.mu.Unlock()
	return ch
}

func (rp *RunningProcess) Unsubscribe(ch chan string) {
	rp.mu.Lock()
	delete(rp.subscribers, ch)
	rp.mu.Unlock()
	close(ch)
}

type processKey struct {
	project string
	service string
}

type Runner struct {
	mu        sync.RWMutex
	processes map[processKey]*RunningProcess
}

func NewRunner() *Runner {
	return &Runner{processes: make(map[processKey]*RunningProcess)}
}

func (r *Runner) Start(projectName, serviceName, command, workDir string) error {
	key := processKey{projectName, serviceName}

	r.mu.Lock()
	if rp, exists := r.processes[key]; exists && rp.Status == StatusRunning {
		r.mu.Unlock()
		return fmt.Errorf("service %q is already running", serviceName)
	}

	parts := strings.Fields(command)
	if len(parts) == 0 {
		r.mu.Unlock()
		return fmt.Errorf("empty command for service %q", serviceName)
	}

	cmd := exec.Command(parts[0], parts[1:]...)
	cmd.Dir = workDir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		r.mu.Unlock()
		return fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		r.mu.Unlock()
		return fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		r.mu.Unlock()
		return fmt.Errorf("start command: %w", err)
	}

	rp := &RunningProcess{
		cmd:         cmd,
		PID:         cmd.Process.Pid,
		Status:      StatusRunning,
		subscribers: make(map[chan string]struct{}),
	}
	r.processes[key] = rp
	r.mu.Unlock()

	go pipeLines(stdout, rp)
	go pipeLines(stderr, rp)

	go func() {
		cmd.Wait()
		r.mu.Lock()
		if current, ok := r.processes[key]; ok && current == rp {
			if rp.Status == StatusRunning {
				rp.Status = StatusError
			}
		}
		r.mu.Unlock()
	}()

	return nil
}

func (r *Runner) StopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, rp := range r.processes {
		if rp.Status == StatusRunning {
			syscall.Kill(-rp.cmd.Process.Pid, syscall.SIGKILL)
			rp.Status = StatusStopped
		}
	}
}

func (r *Runner) Stop(projectName, serviceName string) error {
	key := processKey{projectName, serviceName}

	r.mu.Lock()
	defer r.mu.Unlock()

	rp, exists := r.processes[key]
	if !exists || rp.Status != StatusRunning {
		return fmt.Errorf("service %q is not running", serviceName)
	}

	if err := syscall.Kill(-rp.cmd.Process.Pid, syscall.SIGKILL); err != nil {
		return fmt.Errorf("kill process group: %w", err)
	}
	rp.Status = StatusStopped
	return nil
}

func (r *Runner) GetStatus(projectName, serviceName string) ServiceStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if rp, ok := r.processes[processKey{projectName, serviceName}]; ok {
		return rp.Status
	}
	return StatusStopped
}

func (r *Runner) GetLogs(projectName, serviceName string) []string {
	r.mu.RLock()
	rp, ok := r.processes[processKey{projectName, serviceName}]
	r.mu.RUnlock()
	if !ok {
		return nil
	}
	return rp.Logs()
}

func (r *Runner) GetProcess(projectName, serviceName string) *RunningProcess {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.processes[processKey{projectName, serviceName}]
}

func pipeLines(r io.Reader, rp *RunningProcess) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		rp.appendLog(scanner.Text())
	}
}
