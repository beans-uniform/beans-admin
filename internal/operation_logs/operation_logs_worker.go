package operationlogs

import (
	"context"
	"sync"
	"time"

	"beans/admin/internal/dao"
	"beans/admin/internal/logger"
	"beans/admin/internal/model/model_core"

	"gorm.io/gorm"
)

// LogEvent represents an operation log event
type LogEvent struct {
	Log       *model_core.CoreOperationLogs
	Timestamp time.Time
}

// Worker handles asynchronous operation log writing
type Worker struct {
	db           *gorm.DB
	logChan      chan *LogEvent
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
	isRunning    bool
	runMutex     sync.RWMutex
	batchSize    int
	batchTimeout time.Duration
}

// WorkerConfig configures the worker
type WorkerConfig struct {
	ChannelSize  int           // Size of log channel buffer
	BatchSize    int           // Max logs to batch write
	BatchTimeout time.Duration // Max time to wait for batch
	WorkerCount  int           // Number of worker goroutines
}

// DefaultWorkerConfig returns default worker configuration
func DefaultWorkerConfig() WorkerConfig {
	return WorkerConfig{
		ChannelSize:  1000,
		BatchSize:    100,
		BatchTimeout: 1 * time.Second,
		WorkerCount:  3,
	}
}

// NewWorker creates a new operation log worker
func NewWorker(db *gorm.DB, config WorkerConfig) *Worker {
	ctx, cancel := context.WithCancel(context.Background())
	return &Worker{
		db:           db,
		logChan:      make(chan *LogEvent, config.ChannelSize),
		ctx:          ctx,
		cancel:       cancel,
		batchSize:    config.BatchSize,
		batchTimeout: config.BatchTimeout,
	}
}

// Start starts the worker goroutines
func (w *Worker) Start(workerCount int) {
	w.runMutex.Lock()
	if w.isRunning {
		w.runMutex.Unlock()
		return
	}
	w.isRunning = true
	w.runMutex.Unlock()

	log := logger.FromContext(w.ctx)
	log.Infof("Starting operation log worker with %d workers", workerCount)

	for i := 0; i < workerCount; i++ {
		w.wg.Add(1)
		go w.worker(i)
	}
}

// Stop stops the worker goroutines
func (w *Worker) Stop() {
	w.runMutex.Lock()
	if !w.isRunning {
		w.runMutex.Unlock()
		return
	}
	w.runMutex.Unlock()

	log := logger.FromContext(w.ctx)
	log.Info("Stopping operation log worker")

	w.cancel()
	close(w.logChan)
	w.wg.Wait()

	w.runMutex.Lock()
	w.isRunning = false
	w.runMutex.Unlock()

	log.Info("Operation log worker stopped")
}

// IsRunning returns whether the worker is running
func (w *Worker) IsRunning() bool {
	w.runMutex.RLock()
	defer w.runMutex.RUnlock()
	return w.isRunning
}

// add log event to channel
func (w *Worker) AddLogEvent(log *model_core.CoreOperationLogs) {
	event := &LogEvent{
		Log:       log,
		Timestamp: time.Now(),
	}
	w.logChan <- event
}

// worker processes log events
func (w *Worker) worker(id int) {
	defer w.wg.Done()

	log := logger.FromContext(w.ctx)
	log.Infof("Operation log worker %d started", id)

	batch := make([]*model_core.CoreOperationLogs, 0, w.batchSize)
	ticker := time.NewTicker(w.batchTimeout)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			// Flush remaining logs before stopping
			if len(batch) > 0 {
				w.writeBatch(batch)
			}
			log.Infof("Operation log worker %d stopped", id)
			return

		case event, ok := <-w.logChan:
			if !ok {
				// Channel closed, flush remaining logs
				if len(batch) > 0 {
					w.writeBatch(batch)
				}
				log.Infof("Operation log worker %d channel closed", id)
				return
			}

			batch = append(batch, event.Log)

			// Write batch if full
			if len(batch) >= w.batchSize {
				w.writeBatch(batch)
				batch = batch[:0] // Reset batch
				ticker.Reset(w.batchTimeout)
			}

		case <-ticker.C:
			// Write batch on timeout
			if len(batch) > 0 {
				w.writeBatch(batch)
				batch = batch[:0] // Reset batch
			}
		}
	}
}

// writeBatch writes a batch of logs to database
func (w *Worker) writeBatch(logs []*model_core.CoreOperationLogs) {
	log := logger.FromContext(w.ctx)

	if err := w.db.CreateInBatches(logs, len(logs)).Error; err != nil {
		log.Errorf("Failed to write operation log batch (size=%d): %v", len(logs), err)
	} else {
		log.Debugf("Successfully wrote operation log batch (size=%d)", len(logs))
	}
}

// LogAsync asynchronously logs an operation
func (w *Worker) LogAsync(opLog *model_core.CoreOperationLogs) error {
	event := &LogEvent{
		Log:       opLog,
		Timestamp: time.Now(),
	}

	select {
	case w.logChan <- event:
		return nil
	case <-time.After(1 * time.Second):
		// If channel is full, write synchronously as fallback
		log := logger.FromContext(w.ctx)
		log.Warn("Operation log channel full, writing synchronously")
		return dao.CreateOperationLog(w.db, opLog)
	}
}

// LogSync synchronously logs an operation
func (w *Worker) LogSync(opLog *model_core.CoreOperationLogs) error {
	return dao.CreateOperationLog(w.db, opLog)
}

// GetChannelLen returns the current length of log channel
func (w *Worker) GetChannelLen() int {
	return len(w.logChan)
}

// GetChannelCap returns the capacity of log channel
func (w *Worker) GetChannelCap() int {
	return cap(w.logChan)
}
