package sensors

import (
	"context"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

type FileWatcher struct {
	paths  []string
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

func NewFileWatcher(paths []string) *FileWatcher {
	return &FileWatcher{
		paths: paths,
		done:  make(chan struct{}),
	}
}

func (fw *FileWatcher) Start(ctx context.Context, eventCh chan<- SensorEvent) {
	ctx, cancel := context.WithCancel(ctx)
	fw.mu.Lock()
	fw.cancel = cancel
	fw.mu.Unlock()

	defer close(fw.done)

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}
	defer watcher.Close()

	for _, path := range fw.paths {
		if err := watcher.Add(path); err != nil {
			continue
		}
	}

	for {
		select {
		case <-ctx.Done():
			return
		case evt, ok := <-watcher.Events:
			if !ok {
				return
			}

			var eventType string
			switch {
			case evt.Op&fsnotify.Create != 0:
				eventType = "file_created"
			case evt.Op&fsnotify.Write != 0:
				eventType = "file_modified"
			case evt.Op&fsnotify.Remove != 0:
				eventType = "file_deleted"
			case evt.Op&fsnotify.Rename != 0:
				eventType = "file_renamed"
			default:
				eventType = "file_other"
			}

			select {
			case <-ctx.Done():
				return
			case eventCh <- SensorEvent{
				Source:    "filewatcher",
				Type:      eventType,
				Timestamp: time.Now(),
				Data: map[string]interface{}{
					"path": evt.Name,
					"op":   evt.Op.String(),
				},
			}:
			}

		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			select {
			case <-ctx.Done():
				return
			case eventCh <- SensorEvent{
				Source:    "filewatcher",
				Type:      "error",
				Timestamp: time.Now(),
				Data: map[string]interface{}{
					"error": err.Error(),
				},
			}:
			}
		}
	}
}

func (fw *FileWatcher) Stop() {
	fw.mu.Lock()
	if fw.cancel != nil {
		fw.cancel()
	}
	fw.mu.Unlock()
	<-fw.done
}
