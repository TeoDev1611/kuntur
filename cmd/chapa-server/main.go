package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	zmq "github.com/pebbe/zmq4"
	"github.com/teogal/chapa-ia/pkg/detector"
	"github.com/teogal/chapa-ia/pkg/stream"
)

var (
	camManager = detector.NewCameraManager()
	buffer     = stream.NewRingBuffer(100)
)

func main() {
	// 1. ZMQ Setup
	context, _ := zmq.NewContext()
	defer context.Term()
	sender, _ := context.NewSocket(zmq.PUSH)
	defer sender.Close()

	// Optimizaciones de latencia:
	sender.SetSndhwm(5) // Solo buffer de 5 frames
	sender.Connect("tcp://localhost:5555")

	// 2. Dispatcher
	go func() {
		for {
			frame := buffer.Pop()
			// Enviar ID de cámara seguido de los bytes del frame
			sender.Send(frame.CameraID, zmq.SNDMORE)
			sender.SendBytes(frame.Data, 0)
		}
	}()

	// 3. API Handlers
	http.Handle("/", http.FileServer(http.Dir("./web")))
	// Servir las capturas para que se vean en la web
	http.Handle("/captures/", http.StripPrefix("/captures/", http.FileServer(http.Dir("./data/captures"))))

	http.HandleFunc("/api/captures", func(w http.ResponseWriter, r *http.Request) {
		files, err := os.ReadDir("./data/captures")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var names []string
		for _, f := range files {
			if !f.IsDir() {
				names = append(names, f.Name())
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(names)
	})

	http.HandleFunc("/api/cameras", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(camManager.GetCameras())
			return
		}

		if r.Method == http.MethodPost {
			var req struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				fmt.Printf("❌ Error decodificando POST: %v\n", err)
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			fmt.Printf("📥 Registrando nueva cámara: %s (%s)\n", req.Name, req.URL)

			id := fmt.Sprintf("cam-%d", time.Now().Unix())
			newCam := detector.CameraConfig{
				ID:     id,
				Name:   req.Name,
				URL:    req.URL,
				Status: "connecting",
			}

			camManager.AddCamera(newCam)

			// Iniciar captura real
			go func(c detector.CameraConfig) {
				client := stream.StreamClient{
					CameraID: c.ID,
					URL:      c.URL,
					Buffer:   buffer,
				}

				err := client.Start()
				if err != nil {
					fmt.Printf("❌ Error en cámara %s: %v\n", c.Name, err)
					c.Status = "error"
				} else {
					c.Status = detector.StatusOnline
				}
				camManager.AddCamera(c)
			}(newCam)

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(newCam)
			return
		}
	})

	// 4. Start Server
	go func() {
		port := "8888"
		fmt.Printf("🌐 Chapa IA UI: http://localhost:%s\n", port)
		if err := http.ListenAndServe(":"+port, nil); err != nil {
			log.Fatalf("Error en servidor web: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	fmt.Println("\n🛑 Apagando Chapa IA...")
}
