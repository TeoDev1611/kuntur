import zmq
import time

def start_bridge():
    context = zmq.Context()
    receiver = context.socket(zmq.PULL)
    receiver.bind("tcp://*:5555")
    
    print("🧠 Python Brain: Ready to receive RAW frames on tcp://*:5555...")
    
    frame_count = 0
    start_time = time.time()

    while True:
        try:
            # Receive raw bytes (the frame data)
            frame_data = receiver.recv()
            frame_count += 1
            
            # Simple metrics every 100 frames
            if frame_count % 100 == 0:
                elapsed = time.time() - start_time
                fps = frame_count / elapsed
                print(f"📊 Processed {frame_count} frames | Current FPS: {fps:.2f} | Last size: {len(frame_data)} bytes")
            
            # Placeholder for YOLO inference:
            # image = cv2.imdecode(np.frombuffer(frame_data, np.uint8), cv2.IMREAD_COLOR)
            
        except KeyboardInterrupt:
            break
        except Exception as e:
            print(f"❌ Error: {e}")
            break

if __name__ == "__main__":
    start_bridge()