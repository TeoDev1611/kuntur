import zmq
import cv2
import numpy as np
import threading
import time
import os
from queue import Queue
from ultralytics import YOLO

# Configuración KUNTUR
CAPTURE_DIR = "data/captures"
camera_streams = {} 
last_capture_time = {} 

def receiver_thread():
    context = zmq.Context()
    receiver = context.socket(zmq.PULL)
    receiver.bind("tcp://*:5555")
    while True:
        try:
            cam_id = receiver.recv_string()
            frame_data = receiver.recv()
            camera_streams[cam_id] = frame_data
        except: break

def start_bridge():
    print("🦅 KUNTUR: Ojo de Halcón - Iniciando Vigilancia Comercial")
    model = YOLO("yolov8n.pt") 
    SECURITY_CLASSES = [0, 24, 26, 28] 
    
    t = threading.Thread(target=receiver_thread, daemon=True)
    t.start()

    while True:
        try:
            if not camera_streams:
                time.sleep(0.1)
                continue

            for cam_id in list(camera_streams.keys()):
                frame_data = camera_streams[cam_id]
                nparr = np.frombuffer(frame_data, np.uint8)
                frame = cv2.imdecode(nparr, cv2.IMREAD_COLOR)

                if frame is not None:
                    results = model(frame, verbose=False, conf=0.4, classes=SECURITY_CLASSES)[0]
                    
                    has_person = False
                    has_bag = False
                    reason = ""

                    for box in results.boxes:
                        cls = int(box.cls[0])
                        if cls == 0: has_person = True
                        if cls in [24, 26, 28]: has_bag = True
                    
                    if has_person and has_bag:
                        reason = "Sujeto con Mochila/Bolso"
                    elif has_person and len(results.boxes.cls) > 3:
                        reason = "Aglomeracion Detectada"

                    now = time.time()
                    if reason != "" and (now - last_capture_time.get(cam_id, 0)) > 10:
                        timestamp = time.strftime("%H%M%S")
                        filename = f"ALERTA_{cam_id}_{timestamp}.jpg"
                        filepath = os.path.join(CAPTURE_DIR, filename)
                        
                        img_alert = results.plot()
                        cv2.putText(img_alert, f"ALERTA: {reason}", (20, 50), 
                                    cv2.FONT_HERSHEY_SIMPLEX, 0.8, (0, 0, 255), 2)
                        
                        cv2.imwrite(filepath, img_alert)
                        last_capture_time[cam_id] = now
                        print(f"🚨 ALERTA KUNTUR: {reason}")

                    # Visualización
                    annotated = results.plot()
                    cv2.putText(annotated, f"KUNTUR - {cam_id}", (10, 30), cv2.FONT_HERSHEY_SIMPLEX, 0.7, (255, 255, 255), 2)
                    cv2.imshow("KUNTUR - Vigilancia Inteligente", annotated)
                
                if cv2.waitKey(1) & 0xFF == ord('q'): return

        except Exception as e:
            print(f"❌ Error Kuntur: {e}")
            time.sleep(0.1)

if __name__ == "__main__":
    start_bridge()