package wallpaper

import (
	"context"
	"errors"
	"golang.org/x/time/rate"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/dixieflatline76/Spice/v2/pkg/provider"
	"github.com/dixieflatline76/Spice/v2/util/log"
)

// Pipeline manages a pool of workers to process image downloads.
type Pipeline struct {
	jobChan    chan DownloadJob
	dispatcher *Dispatcher
	resultChan chan ProcessResult
	cmdChan    chan StateCmd
	workerWg   sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
	config     *Config
	store      *ImageStore
	processor  ProcessFunc
	workHold   func() time.Duration // SetWorkHold
}

// DownloadJob represents a task to download and process an image.
type DownloadJob struct {
	Ctx      context.Context
	Image    provider.Image
	Provider provider.ImageProvider
}

// ProcessResult represents the result of a processed image.
type ProcessResult struct {
	Image provider.Image
	Error error
}

// ProcessFunc is the function signature for processing a job.
type ProcessFunc func(ctx context.Context, job DownloadJob) (provider.Image, error)

type CmdType int

const (
	CmdMarkSeen CmdType = iota
	CmdRemove
	CmdClear
)

type StateCmd struct {
	Type    CmdType
	Payload interface{}
}

// NewPipeline creates a new pipeline with the given configuration and store.
func NewPipeline(ctx context.Context, cfg *Config, store *ImageStore, processor ProcessFunc, apiLim func(provider.ImageProvider) *rate.Limiter, procLim func(provider.ImageProvider) *rate.Limiter) *Pipeline {
	ctx, cancel := context.WithCancel(ctx)
	p := &Pipeline{
		jobChan:    make(chan DownloadJob), // Unbuffered to strictly guarantee pacing execution
		resultChan: make(chan ProcessResult, 100),
		cmdChan:    make(chan StateCmd, 100),
		ctx:        ctx,
		cancel:     cancel,
		config:     cfg,
		store:      store,
		processor:  processor,
	}
	p.dispatcher = NewDispatcher(ctx, p.jobChan, apiLim, procLim, &p.workerWg)
	return p
}

// Start starts the worker pool.
func (p *Pipeline) Start(workerCount int) {
	log.Printf("Starting Pipeline with %d workers", workerCount)
	for i := 0; i < workerCount; i++ {
		p.workerWg.Add(1)
		go p.workerLoop(i)
	}

	// Start a collector goroutine to process results and add them to store
	// Start a collector goroutine to process results and add them to store
	go p.stateManagerLoop()
}

// Stop stops the pipeline and waits for workers to finish.
func (p *Pipeline) Stop() {
	log.Println("Stopping Pipeline...")
	p.cancel() // Signal cancellation
	p.workerWg.Wait()
	close(p.resultChan) // Close result channel after workers are done
	log.Println("Pipeline Stopped.")
}

// SetDownloadHold makes each provider's jobs wait while hold returns a pause
// for it (see downloadBackoff). Call it before the first Submit.
func (p *Pipeline) SetDownloadHold(hold func(providerID string) time.Duration) {
	p.dispatcher.hold = hold
}

// SetWorkHold makes every worker wait, before it starts a job, while hold returns a pause: the
// pause in full screen (S2-18). The dispatcher's per-provider hold alone let one job per provider
// through, already past its check and waiting for a worker. Call it before Start.
func (p *Pipeline) SetWorkHold(hold func() time.Duration) {
	p.workHold = hold
}

// waitForWork blocks while the work hold applies; false when the pipeline or the job ended.
func (p *Pipeline) waitForWork(jobCtx context.Context) bool {
	if p.workHold == nil {
		return true
	}
	var jobDone <-chan struct{}
	if jobCtx != nil {
		jobDone = jobCtx.Done()
	}
	for {
		wait := p.workHold()
		if wait <= 0 {
			return true
		}
		t := time.NewTimer(wait)
		select {
		case <-t.C:
		case <-p.ctx.Done():
			t.Stop()
			return false
		case <-jobDone:
			t.Stop()
			return false
		}
	}
}

// Submit submits a job to the pipeline perfectly paced by the Dispatcher.
// Returns false if pipeline is stopped or if the provided context is cancelled.
func (p *Pipeline) Submit(ctx context.Context, job DownloadJob) bool {
	// The Dispatcher natively handles provider cooldowns and drops the job
	// into p.jobChan ONLY when it is fully ready to be processed without sleeping.
	return p.dispatcher.Submit(job)
}

// workerLoop is the main loop for a worker goroutine.
func (p *Pipeline) workerLoop(id int) {
	defer p.workerWg.Done()
	log.Debugf("Worker %d started", id)

	for {
		select {
		case <-p.ctx.Done():
			log.Debugf("Worker %d stopping", id)
			return
		default:
			select {
			case <-p.ctx.Done():
				log.Debugf("Worker %d stopping", id)
				return
			case job := <-p.jobChan:
				// Ensure context exists (Testing safety net)
				if job.Ctx == nil {
					job.Ctx = p.ctx
				}
				// Nothing is downloaded or processed while something runs full screen (S2-18).
				if !p.waitForWork(job.Ctx) {
					if p.ctx.Err() != nil {
						return
					}
					continue // the job was cancelled while it waited; it was never started
				}

				// Process the job using the job's context rather than the global pipeline context
				processedImg, err := p.processor(job.Ctx, job)
				p.resultChan <- ProcessResult{Image: processedImg, Error: err}
			}
		}
	}
}

// StateManagerLoop is the single consumer that updates the store.
func (p *Pipeline) stateManagerLoop() {
	for {
		select {
		case res, ok := <-p.resultChan:
			if !ok {
				// Result channel closed, drain commands?
				// For now, if result chan closes, we assume pipeline stopping.
				return
			}
			if res.Error != nil {
				p.logPipelineError(res.Error)
				if res.Image.ID != "" {
					p.store.Add(res.Image)
				}
				continue
			}
			if p.store.isStaleDisplayMode(res.Image) {
				log.Debugf("Pipeline: Dropping %s, processed for a previous display mode.", res.Image.ID)
				continue
			}
			if !p.store.Add(res.Image) {
				// Image already exists (re-processed via backlog healing).
				// Update so the fully-processed result with DerivativePaths lands.
				p.store.replace(res.Image)
			}

		case cmd := <-p.cmdChan:
			switch cmd.Type {
			case CmdMarkSeen:
				p.store.MarkSeen(cmd.Payload.(string))
			case CmdRemove:
				id := cmd.Payload.(string)
				p.store.Remove(id)
				// log.Debugf("Pipeline: Removed image %s from store.", id)
			case CmdClear:
				p.store.Clear()
				log.Printf("Pipeline: Store cleared.")
			}
		case <-p.ctx.Done():
			return
		}
		// Yield to allow Readers (UI) to acquire RLock
		runtime.Gosched()
	}
}

// SendCommand sends a state mutation command to the pipeline manager.
func (p *Pipeline) SendCommand(cmd StateCmd) {
	select {
	case p.cmdChan <- cmd:
	case <-p.ctx.Done():
	}
}

// logPipelineError categorizes and logs errors, ignoring expected ones.
func (p *Pipeline) logPipelineError(err error) {
	errMsg := err.Error()
	if errors.Is(err, ErrImageInProgress) {
		log.Debugf("Pipeline: skipped an image another job is processing (%v)", err)
		return
	}
	if errors.Is(err, ErrInAvoidSet) {
		log.Debugf("Pipeline: skipped a blocked image (%v)", err)
	} else if strings.Contains(errMsg, "smart fit") || strings.Contains(errMsg, "aspect ratio") || strings.Contains(errMsg, "image resolution too low") {
		log.Debugf("Pipeline: %v", err)
	} else if strings.Contains(errMsg, "status 429") || strings.Contains(errMsg, "enrichment") {
		log.Debugf("Pipeline: %v", err)
	} else if strings.Contains(errMsg, "incompatible") {
		log.Debugf("Pipeline: %v", err)
	} else {
		log.Printf("Pipeline Error: %v", err)
	}
}
