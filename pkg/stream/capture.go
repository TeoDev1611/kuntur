package stream

import (
	"bufio"
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/bluenviron/gortsplib/v5"
	"github.com/bluenviron/gortsplib/v5/pkg/base"
	"github.com/bluenviron/gortsplib/v5/pkg/description"
	"github.com/bluenviron/gortsplib/v5/pkg/format"
	"github.com/pion/rtp"
)

type StreamClient struct {
	CameraID string
	URL      string
	Buffer   *RingBuffer
}

func (s *StreamClient) Start() error {
	if strings.HasPrefix(s.URL, "rtsp://") {
		return s.startRTSP()
	} else if strings.HasPrefix(s.URL, "http://") || strings.HasPrefix(s.URL, "https://") {
		return s.startHTTP()
	}
	return fmt.Errorf("unsupported protocol: %s", s.URL)
}

func (s *StreamClient) startHTTP() error {
	fmt.Printf("🌐 [HTTP] Intentando conectar a: %s\n", s.URL)
	
	client := &http.Client{}

	resp, err := client.Get(s.URL)
	if err != nil {
		return fmt.Errorf("error de conexión: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("servidor respondió con error %d: %s", resp.StatusCode, resp.Status)
	}

	fmt.Printf("✅ [HTTP] Conectado exitosamente. Buscando frames JPEG...\n")

	reader := bufio.NewReader(resp.Body)
	frame_count := 0
	
	for {
		_, err := reader.ReadBytes(0xFF)
		if err != nil {
			return fmt.Errorf("flujo interrumpido: %v", err)
		}
		
		next, err := reader.Peek(1)
		if err != nil || next[0] != 0xD8 {
			continue
		}

		var frame bytes.Buffer
		frame.WriteByte(0xFF)
		
		for {
			b, err := reader.ReadByte()
			if err != nil {
				return err
			}
			frame.WriteByte(b)
			if b == 0xFF {
				nx, _ := reader.Peek(1)
				if len(nx) > 0 && nx[0] == 0xD9 {
					last, _ := reader.ReadByte()
					frame.WriteByte(last)
					break
				}
			}
			if frame.Len() > 5*1024*1024 { break }
		}

		if frame.Len() > 0 {
			frame_count++
			if frame_count % 30 == 0 {
				fmt.Printf("📸 [HTTP] Recibidos %d frames de %s\n", frame_count, s.URL)
			}
			s.Buffer.Push(&Frame{
				CameraID:  s.CameraID,
				Data:      frame.Bytes(),
				Timestamp: time.Now().UnixNano(),
			})
		}
	}
}

func (s *StreamClient) startRTSP() error {
	u, err := base.ParseURL(s.URL)
	if err != nil { return err }

	c := &gortsplib.Client{ Scheme: u.Scheme, Host: u.Host }
	c.OnPacketRTPAny(func(medi *description.Media, forma format.Format, pkt *rtp.Packet) {
		s.Buffer.Push(&Frame{ 
			CameraID:  s.CameraID,
			Data:      pkt.Payload, 
			Timestamp: time.Now().UnixNano(),
		})
	})

	if err := c.Start(); err != nil { return err }
	defer c.Close()

	desc, _, err := c.Describe(u)
	if err != nil { return err }

	if err := c.SetupAll(desc.BaseURL, desc.Medias); err != nil { return err }
	if _, err := c.Play(nil); err != nil { return err }

	fmt.Printf("💪 [RTSP] Conectado a: %s\n", s.URL)
	return c.Wait()
}

func (s *StreamClient) StartDummy() {
	fmt.Println("🎥 Iniciando stream dummy...")
	for i := 0; ; i++ {
		dummyData := make([]byte, 10240)
		for j := range dummyData { dummyData[j] = byte(i % 256) }
		s.Buffer.Push(&Frame{
			CameraID:  "dummy",
			Data:      dummyData, 
			Timestamp: time.Now().UnixNano(),
		})
		time.Sleep(33 * time.Millisecond)
	}
}
