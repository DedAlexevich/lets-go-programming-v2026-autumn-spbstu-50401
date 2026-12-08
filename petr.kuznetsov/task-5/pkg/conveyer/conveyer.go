package conveyer

import (
	"context"
	"sync"
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	stopping chan struct{}
	sendMu   sync.RWMutex
	runMu    sync.Mutex
	started  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		handlers: nil,
		sendMu:   sync.RWMutex{},
		runMu:    sync.Mutex{},
		started:  false,
		size:     size,
		channels: make(map[string]chan string),
		stopping: make(chan struct{}),
	}
}

func (c *Conveyer) channel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(fn func(context.Context, chan string, chan string) error, input, output string) {
	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error { return fn(ctx, in, out) })
}

func (c *Conveyer) RegisterMultiplexer(fn func(context.Context, []chan string, chan string) error, inputs []string, output string) {
	ins, out := c.channelList(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error { return fn(ctx, ins, out) })
}

func (c *Conveyer) RegisterSeparator(fn func(context.Context, chan string, []chan string) error, input string, outputs []string) {
	in, outs := c.channel(input), c.channelList(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error { return fn(ctx, in, outs) })
}
