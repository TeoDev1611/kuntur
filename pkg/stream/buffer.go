package stream

import (
	"sync"
)

// Frame represents a single video frame with its metadata
type Frame struct {
	CameraID  string
	Data      []byte
	Timestamp int64
	Width     int
	Height    int
}

// RingBuffer is a thread-safe circular buffer for Frames
type RingBuffer struct {
	frames []*Frame
	size   int
	head   int
	tail   int
	count  int
	mu     sync.Mutex
	cond   *sync.Cond
}

// NewRingBuffer creates a new RingBuffer of the specified size
func NewRingBuffer(size int) *RingBuffer {
	rb := &RingBuffer{
		frames: make([]*Frame, size),
		size:   size,
	}
	rb.cond = sync.NewCond(&rb.mu)
	return rb
}

// Push adds a new frame to the buffer. If the buffer is full, it drops the oldest frame.
func (rb *RingBuffer) Push(f *Frame) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	rb.frames[rb.tail] = f
	rb.tail = (rb.tail + 1) % rb.size

	if rb.count < rb.size {
		rb.count++
	} else {
		// Overwriting oldest: move head forward
		rb.head = (rb.head + 1) % rb.size
	}

	rb.cond.Signal()
}

// Pop blocks until a frame is available and returns it
func (rb *RingBuffer) Pop() *Frame {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	for rb.count == 0 {
		rb.cond.Wait()
	}

	f := rb.frames[rb.head]
	rb.head = (rb.head + 1) % rb.size
	rb.count--

	return f
}

// Clear empties the buffer
func (rb *RingBuffer) Clear() {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	rb.head = 0
	rb.tail = 0
	rb.count = 0
}
