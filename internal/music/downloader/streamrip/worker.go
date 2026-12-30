package streamrip

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"dev.diomentia.space/muvult/internal/components"
	"dev.diomentia.space/muvult/internal/music/downloader"
)

type Worker struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	process *workerProcess
}

type workerProcess struct {
	cmd *exec.Cmd
	mu  sync.Mutex

	stdin     io.WriteCloser
	encoder   *jsontext.Encoder
	encoderMu sync.Mutex

	requestID  int
	pending    map[int]chan workerReply
	readerErr  error
	readerDone chan struct{}
}

type workerReply struct {
	result jsontext.Value
	err    error
}

func (w *Worker) Create() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.process != nil {
		return downloader.ErrWorkerAlreadyCreated
	}

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, components.Streamrip.Path())
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return err
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		stdin.Close()
		return err
	}

	if err := cmd.Start(); err != nil {
		cancel()
		return err
	}

	w.cancel = cancel
	w.process = &workerProcess{
		cmd:        cmd,
		stdin:      stdin,
		encoder:    jsontext.NewEncoder(stdin),
		pending:    make(map[int]chan workerReply),
		readerDone: make(chan struct{}),
	}

	go w.process.readResponses(jsontext.NewDecoder(stdout))

	return nil
}

func (w *Worker) Call(message string) (string, error) {
	w.mu.Lock()
	p := w.process
	if p == nil {
		w.mu.Unlock()
		return "", errors.New("worker isn't running")
	}
	w.mu.Unlock()

	p.mu.Lock()
	if p.readerErr != nil {
		p.mu.Unlock()
		return "", p.readerErr
	}

	encoder := p.encoder

	p.requestID += 1
	id := p.requestID
	req := map[string]any{
		"id":   id,
		"echo": message,
	}

	pending := make(chan workerReply, 1)
	p.pending[id] = pending
	p.mu.Unlock()

	p.encoderMu.Lock()
	if err := json.MarshalEncode(encoder, req); err != nil {
		p.encoderMu.Unlock()
		p.mu.Lock()
		delete(p.pending, id)
		p.mu.Unlock()
		return "", err
	}
	p.encoderMu.Unlock()

	reply := <-pending
	if reply.err != nil {
		return "", reply.err
	}

	var result struct {
		Text string `json:"text"`
	}

	if err := json.Unmarshal(reply.result, &result); err != nil {
		return "", err
	}

	return result.Text, nil
}

func (w *Worker) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.process == nil {
		return nil
	}

	err := w.process.stdin.Close()
	cancelTimer := time.AfterFunc(10*time.Second, w.cancel)
	<-w.process.readerDone
	err = errors.Join(err, w.process.cmd.Wait())
	cancelTimer.Stop()
	w.cancel()

	w.cancel = nil
	w.process = nil

	return err
}

func (p *workerProcess) readResponses(decoder *jsontext.Decoder) {
	defer close(p.readerDone)

	for {
		var response struct {
			ID     *int           `json:"id"`
			Result jsontext.Value `json:"result"`
			Error  string         `json:"error"`
		}

		err := json.UnmarshalDecode(decoder, &response)

		if err == nil && response.ID == nil {
			err = errors.New("response has no ID")
		}

		if err != nil {
			p.mu.Lock()
			p.readerErr = err
			for id, reply := range p.pending {
				delete(p.pending, id)
				reply <- workerReply{err: err}
			}
			p.mu.Unlock()
			return
		}

		id := *response.ID

		p.mu.Lock()
		reply, ok := p.pending[id]
		delete(p.pending, id)
		p.mu.Unlock()

		if ok {
			var responseErr error
			if response.Error != "" {
				responseErr = errors.New(response.Error)
			}

			reply <- workerReply{result: response.Result, err: responseErr}
		}
	}
}
