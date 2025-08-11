package internal

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
)

// by default we expire the process after 5 minutes
type proc struct {
	m       *sync.Mutex
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	scanner *bufio.Scanner
}

func newProc(filepath string) (*proc, error) {
	cmd := exec.Command("dotnet-dump", "analyze", filepath)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	s := bufio.NewScanner(stdout)

	proc := &proc{
		m:       &sync.Mutex{},
		cmd:     cmd,
		stdin:   stdin,
		stdout:  stdout,
		scanner: s,
	}

	_, err = proc.receive()
	if err != nil {
		return nil, err
	}

	return proc, nil
}

func (p *proc) send(command string, args []string) error {
	cmd := strings.Join(append([]string{command}, args...), " ")
	_, err := fmt.Fprintln(p.stdin, strings.TrimSpace(cmd))
	if err != nil {
		return err
	}

	return nil
}

func (p *proc) receive() (string, error) {
	lines := ""
	for p.scanner.Scan() {
		if s := p.scanner.Text(); s != "<END_COMMAND_OUTPUT>" {
			lines += p.scanner.Text()
		} else {
			break
		}
	}

	return lines, nil
}

func (p *proc) execute(command string, args []string) (string, error) {
	p.m.Lock()
	defer p.m.Unlock()
	p.send(command, args)

	return p.receive()
}

func (p *proc) Close() error {
	p.m.Lock()
	defer p.m.Unlock()

	p.send("exit", []string{})

	return p.cmd.Wait()
}

type processCache struct {
	m *sync.Mutex

	procs map[string]*proc
}

func newProcessCache() *processCache {
	return &processCache{
		m:     &sync.Mutex{},
		procs: make(map[string]*proc, 0),
	}
}

func (p *processCache) process(filepath string) error {
	p.m.Lock()
	defer p.m.Unlock()

	if _, ok := p.procs[filepath]; !ok {
		proc, err := newProc(filepath)
		if err != nil {
			return err
		}

		p.procs[filepath] = proc
	}

	return nil
}

func (p *processCache) execute(filepath string, command string, args []string) (string, error) {
	p.m.Lock()
	defer p.m.Unlock()

	proc := p.procs[filepath]

	return proc.execute(command, args)
}

func (p *processCache) Close() error {
	p.m.Lock()
	defer p.m.Unlock()

	for _, v := range p.procs {
		// ignore errors for now
		v.Close()
	}

	return nil
}
