package conveyer

import (
	"context"
	"errors"
	"sync"
)

type task func(ctx context.Context) error

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	tasks    []task
	done     chan struct{}
	doneOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreate(id string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, ok := c.channels[id]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[id] = ch
	}
	return ch
}

func (c *Conveyer) addTask(t task) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tasks = append(c.tasks, t)
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	in := c.getOrCreate(input)
	out := c.getOrCreate(output)
	c.addTask(func(ctx context.Context) error { return fn(ctx, in, out) })
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	ins := make([]chan string, 0, len(inputs))
	for _, id := range inputs {
		ins = append(ins, c.getOrCreate(id))
	}
	out := c.getOrCreate(output)
	c.addTask(func(ctx context.Context) error { return fn(ctx, ins, out) })
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in := c.getOrCreate(input)
	outs := make([]chan string, 0, len(outputs))
	for _, id := range outputs {
		outs = append(outs, c.getOrCreate(id))
	}
	c.addTask(func(ctx context.Context) error { return fn(ctx, in, outs) })
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	ch, ok := c.channels[input]
	if !ok {
		return errors.New("chan not found")
	}

	select {
	case <-c.done:
		return errors.New("conveyer stopped")
	default:
	}

	select {
	case ch <- data:
		return nil
	case <-c.done:
		return errors.New("conveyer stopped")
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, ok := c.channels[output]
	c.mu.RUnlock()
	if !ok {
		return "", errors.New("chan not found")
	}

	v, ok := <-ch
	if !ok {
		return "undefined", nil
	}
	return v, nil
}

func (c *Conveyer) shutdown() {
	c.doneOnce.Do(func() {
		close(c.done)

		c.mu.Lock()
		defer c.mu.Unlock()
		for _, ch := range c.channels {
			close(ch)
		}
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	tasks := append([]task(nil), c.tasks...)
	c.mu.RUnlock()

	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	for _, t := range tasks {
		wg.Add(1)
		go func(t task) {
			defer wg.Done()
			if err := t(ctx); err != nil {
				errOnce.Do(func() {
					firstErr = err
					cancel()
				})
			}
		}(t)
	}

	wg.Wait()
	c.shutdown()

	return firstErr
}
