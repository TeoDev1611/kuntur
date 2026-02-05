# 🦅 KUNTUR - Contexto del Proyecto IA

## 👮‍♂️ Resumen
**Kuntur** es el sucesor de Chapa IA. Un sistema de vigilancia comercial enfocado en prevenir robos mediante el análisis de comportamiento (mochilas, bolsos) y flujo de personas.

## 🛠️ Stack Tecnológico
- **ZMQ Bridge:** Patrón PUSH/PULL para envío de frames multicanal.
- **Go Side:** `gortsplib/v5` para RTSP y lector MJPEG custom para HTTP.
- **Python Side:** Ultralytics YOLOv8 con inferencia optimizada (multithreading y skip-frames).
- **Frontend:** HTML5/CSS3/JS puro para máxima compatibilidad.

## 📊 Progreso de Fases

### ✅ Fase 1 & 2 (Completadas)
- [x] Ingestor multicanal (Go).
- [x] Bridge multipart (ID Cámara + Data).
- [x] Inferencia YOLOv8 en Python (Personas, Vehículos, Mochilas).
- [x] Multiviewer dinámico en ventana OpenCV.

### ✅ Fase 3 (Evidencia)
- [x] Servidor de archivos estáticos en Go para capturas.
- [x] Lógica de guardado por importancia comercial.
- [x] Muro de evidencias en el Dashboard Web.

### 🚧 Fase 4 (Siguiente paso)
- [ ] Integración de Bot de Telegram para alertas remotas.
- [ ] Implementación de base de datos ligera (SQLite) para historial de eventos.
- [ ] Traducción completa de logs y mensajes de sistema.

## 📝 Notas Técnicas
- **Python 3.14:** Precaución con dependencias externas, preferir implementaciones nativas o librerías maduras (OpenCV/Ultralytics).
- **Optimización:** La inferencia se realiza 1 de cada 2 frames para mantener fluidez en CPUs domésticas.
