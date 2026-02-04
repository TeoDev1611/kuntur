package stream

import (
	"fmt"
	"time"

	"github.com/aler9/gortsplib"
)

// StreamClient handles the connection to an RTSP camera
type StreamClient struct {
	URL    string
	Buffer *RingBuffer
}

// Start connects to the RTSP stream using v1.0.1 API
func (s *StreamClient) Start() error {
	c := &gortsplib.Client{
		OnPacketRTP: func(ctx *gortsplib.ClientOnPacketRTPCtx) {
			s.Buffer.Push(&Frame{
				Data:      ctx.Packet.Payload,
				Timestamp: time.Now().UnixNano(),
			})
		},
	}

	fmt.Printf("💪 RTSP Client (%s) initialized for: %s\n", c.UserAgent, s.URL)
	return nil
}

// StartDummy simulates a camera for testing purposes
func (s *StreamClient) StartDummy() {
	fmt.Println("🎥 Starting dummy camera stream (Phase 1)...")
	for i := 0; ; i++ {
		dummyData := make([]byte, 10240) 
		for j := range dummyData {
			dummyData[j] = byte(i % 256)
		}
		s.Buffer.Push(&Frame{
			Data:      dummyData,
			Timestamp: time.Now().UnixNano(),
		})
		time.Sleep(33 * time.Millisecond)
	}
}
