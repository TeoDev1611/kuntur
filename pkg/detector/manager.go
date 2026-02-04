package detector

import (
	"sync"
)

type CameraStatus string

const (
	StatusOnline  CameraStatus = "online"
	StatusOffline CameraStatus = "offline"
)

type CameraConfig struct {
	ID     string       `json:"id"`
	Name   string       `json:"name"`
	URL    string       `json:"url"`
	Status CameraStatus `json:"status"`
}

type CameraManager struct {
	Cameras map[string]*CameraConfig
	mu      sync.RWMutex
}

func NewCameraManager() *CameraManager {
	return &CameraManager{
		Cameras: make(map[string]*CameraConfig),
	}
}

func (cm *CameraManager) AddCamera(cam CameraConfig) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.Cameras[cam.ID] = &cam
}

func (cm *CameraManager) GetCameras() []CameraConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	var list []CameraConfig
	for _, cam := range cm.Cameras {
		list = append(list, *cam)
	}
	return list
}
