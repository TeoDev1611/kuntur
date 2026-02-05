# 🦅 KUNTUR | Vigilancia Inteligente para Comercios

**Kuntur** (del quechua: *Cóndor*) es un sistema de vigilancia local-first diseñado para la seguridad en locales comerciales (tiendas de ropa, restaurantes, almacenes). Utiliza Inteligencia Artificial para detectar comportamientos sospechosos y aglomeraciones en tiempo real.

![Licencia](https://img.shields.io/badge/license-MIT-blue.svg)
![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)
![Python](https://img.shields.io/badge/Python-3.10+-3776AB?logo=python)
![YOLOv8](https://img.shields.io/badge/AI-YOLOv8-FF6F00?logo=ultralytics)

## 🚀 Características
- **Arquitectura Híbrida:** Ingestor de video de alto rendimiento en Go y cerebro de IA en Python unidos por ZeroMQ.
- **Detección Comercial:** Prioriza la detección de personas con mochilas, bolsos y aglomeraciones.
- **Multi-Protocolo:** Soporte para cámaras RTSP (profesionales) y HTTP/MJPEG (móviles/genéricas).
- **Dashboard en Tiempo Real:** Interfaz moderna para el monitoreo de múltiples cámaras y visualización de alertas.
- **Evidencia Automática:** Captura de imágenes instantánea ante eventos sospechosos.

## 🛠️ Arquitectura Técnica
1. **The Muscles (Go):** Gestiona la conexión con las cámaras y un Ring Buffer de frames para asegurar cero pérdida de datos.
2. **The Bridge (ZMQ):** Puente de baja latencia que transfiere frames crudos a Python.
3. **The Brain (Python):** Ejecuta modelos de visión por computadora (Ultralytics YOLOv8) para el análisis de seguridad.

## 📦 Instalación y Configuración

### Requisitos Previos
- **Go** (v1.21 o superior)
- **Python** (v3.10 o superior)
- **OpenCV** y dependencias de sistema.

### Setup Rápido
1. Clona el repositorio:
   ```bash
   git clone https://github.com/tu-usuario/kuntur.git
   cd kuntur
   ```

2. Configura el entorno:
   ```bash
   make setup
   ```

3. Ejecuta el sistema (en dos terminales):
   - **Terminal 1 (IA):** `make run-bridge`
   - **Terminal 2 (Servidor):** `make run-ingestor`

4. Accede al dashboard: `http://localhost:8080`

## 📋 Roadmap de Desarrollo
- [x] Fase 1: Ingestor Go y Bridge ZMQ.
- [x] Fase 2: Integración de IA YOLOv8 y Multiviewer.
- [x] Fase 3: Sistema de Captura de Evidencia.
- [ ] Fase 4: Notificaciones en tiempo real (Telegram/WhatsApp).
- [ ] Fase 5: Base de Datos de Eventos y Reportes.
- [ ] Fase 6: Autenticación y Seguridad de Acceso.

## 🤝 Contribuciones
¡Kuntur es un proyecto abierto! Si tienes ideas para mejorar la vigilancia comunitaria o comercial, siéntete libre de abrir un PR.

---
Desarrollado con ❤️ para la seguridad local.