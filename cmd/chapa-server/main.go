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

	"github.com/teogal/chapa-ia/pkg/detector"
	"github.com/teogal/chapa-ia/pkg/stream"
	zmq "github.com/pebbe/zmq4"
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
	sender.Connect("tcp://localhost:5555")

	// 2. Dispatcher
	go func() {
		for {
			frame := buffer.Pop()
			sender.SendBytes(frame.Data, 0)
		}
	}()

	// 3. API Handlers
	http.Handle("/", http.FileServer(http.Dir("./web")))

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
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			
			id := fmt.Sprintf("cam-%d", time.Now().Unix())
			newCam := detector.CameraConfig{
				ID:     id,
				Name:   req.Name,
				URL:    req.URL,
				Status: detector.StatusOffline, // Empieza offline hasta que verifiquemos
			}
			
			// Simular verificación de conexión
			go func(c detector.CameraConfig) {
				fmt.Printf("🔍 Verificando cámara: %s\n", c.URL)
				time.Sleep(2 * time.Second) // Simular delay de conexión
				c.Status = detector.StatusOnline
				camManager.AddCamera(c)
				fmt.Printf("✅ Cámara conectada: %s\n", c.Name)
			}(newCam)

			camManager.AddCamera(newCam)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(newCam)
			return
		}
	})

	// 4. Start Server
	go func() {
		port := "8080"
		fmt.Printf("🌐 Chapa IA UI: http://localhost:%s\n", port)
		if err := http.ListenAndServe(":"+port, nil); err != nil {
			log.Fatalf("Error en servidor web: %v", err)
		}
	}()

	// Inicializar con una cámara dummy de ejemplo
	camManager.AddCamera(detector.CameraConfig{
		ID:     "cam-default",
		Name:   "Entrada Principal (Simulada)",
		URL:    "rtsp://local-chapa/stream1",
		Status: detector.StatusOnline,
	})
	
	go func() {
		client := stream.StreamClient{Buffer: buffer}
		client.StartDummy()
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	fmt.Println("\n🛑 Apagando Chapa IA...")
}
