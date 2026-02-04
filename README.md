# 👮‍♂️ Chapa IA: Inteligencia Artificial para la Seguridad Comunitaria

**Chapa IA** es un sistema de vigilancia distribuida de código abierto diseñado
específicamente para el contexto de inseguridad en **Ecuador**. A diferencia de
los sistemas de cámaras tradicionales que solo graban, **Chapa IA** analiza,
entiende y alerta sobre patrones delictivos en tiempo real utilizando Visión
Computacional y lógica de eventos distribuida.

> **Misión:** Empoderar a los barrios ecuatorianos con tecnología de punta,
> gratuita y fácil de instalar, para prevenir delitos antes de que ocurran.

---

## 🏗️ Arquitectura del Sistema

El sistema utilize una arquitectura híbrida de alto rendimiento para garantizar
que pueda correr en hardware modesto (nodos de barrio) sin depender de la nube.

1. **Chapa-Ingestor (Go):** El "músculo". Gestiona flujos RTSP, decodifica
   frames y orquesta la concurrencia.
2. **Chapa-Brain (Python):** El "ojo". Ejecuta modelos YOLOv10 y extracción de
   vectors.
3. **Chapa-Bridge (ZeroMQ):** El "nervio". Puente de ultra-baja latencia para
   transferencia de frames raw.
4. **Chapa-Interface (M3):** El "rostro". Panel de control moderno basado en
   Material Design 3.

---

## 🛠️ Instalación y Uso Rápido

### Requisitos

- Go 1.22+
- Python 3.12+
- Bibliotecas de sistema para ZeroMQ (`libzmq`)

### Configuración del Entorno

```bash
# 1. Clonar y configurar entorno (instala venv y dependencias python)
make setup

# 2. Compilar el orquestador Go
make build
```

### Ejecución

Para iniciar el sistema completo (Ingestor + UI + Brain Bridge):

```bash
# Terminal 1: Iniciar el cerebro (Python)
make run-bridge

# Terminal 2: Iniciar el orquestador y la interfaz (Go)
make run-ingestor
```

Luego accede a **`http://localhost:8080`** para gestionar tus cámaras.

---

## 📊 Estado Actual del Proyecto

- [x] **Fase 0:** Estructura base y comunicación ZeroMQ establecida.
- [x] **Fase 1:** Ring Buffer de alta performance y transferencia de frames raw.
- [x] **Fase 1.5:** Interfaz de usuario professional con **Material Design 3**.
- [ ] **Fase 2:** Integración de YOLOv10 para detección de amenazas (En
      desarrollo).

---

## 📂 Estructura del Proyecto

```text
chapa-ia/
├── cmd/chapa-server/       # Orquestador principal (Go + Web Server)
├── pkg/
│   ├── detector/           # Gestión de cámaras y alertas
│   ├── stream/             # Captura RTSP y Ring Buffer
├── engine/                 # Motor de IA (Python)
│   ├── bridge/             # Listener ZeroMQ
│   └── core/               # Lógica de inferencia
├── web/                    # Interfaz M3 (HTML/JS)
└── Makefile                # Automatización de build y tareas
```

---

## 🔒 Seguridad y Privacidad

- **Local-First:** Todo el procesamiento ocurre en el nodo local. Sin nube.
- **Privacidad por Diseño:** Preparado para anonimización automática (pixelado).
- **Cifrado Local:** Logs y evidencia protegidos con AES-256.

