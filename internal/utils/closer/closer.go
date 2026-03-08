package closer

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"

	"github.com/Shemistan/agen-router/internal/utils/recovery"
)

var globalCloser = New()

// Add adds cleanup callbacks to the global closer.
func Add(f ...func() error) { globalCloser.Add(f...) }

// Wait blocks until all closer functions are done.
func Wait() { globalCloser.Wait() }

// CloseAll calls all registered closer functions.
func CloseAll() { globalCloser.CloseAll() }

// Closer manages a list of cleanup functions.
type Closer struct {
	mu    sync.Mutex
	once  sync.Once
	done  chan struct{}
	funcs []func() error
}

// New returns a new Closer. If signals are provided it automatically calls CloseAll when one arrives.
func New(sig ...os.Signal) *Closer {
	c := &Closer{done: make(chan struct{})}
	if len(sig) > 0 {
		go func() {
			defer recovery.RecoverGoroutine(context.Background(), "closer-signal-handler")
			ch := make(chan os.Signal, 1)
			signal.Notify(ch, sig...)
			<-ch
			signal.Stop(ch)
			c.CloseAll()
		}()
	}
	return c
}

func (c *Closer) Add(f ...func() error) {
	c.mu.Lock()
	c.funcs = append(c.funcs, f...)
	c.mu.Unlock()
}

func (c *Closer) Wait() { <-c.done }

func (c *Closer) CloseAll() {
	c.once.Do(func() {
		defer close(c.done)

		c.mu.Lock()
		funcs := c.funcs
		c.funcs = nil
		c.mu.Unlock()

		errs := make(chan error, len(funcs))
		for _, f := range funcs {
			go func(f func() error) {
				defer recovery.RecoverGoroutine(context.Background(), "closer-cleanup-func")
				errs <- f()
			}(f)
		}

		for i := 0; i < cap(errs); i++ {
			if err := <-errs; err != nil {
				log.Println("error returned from Closer:", err)
			}
		}
	})
}
