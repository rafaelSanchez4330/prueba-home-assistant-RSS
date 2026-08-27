# Arquitectura y Decisiones de Diseño

Este documento describe la arquitectura técnica, las decisiones de diseño y los trade-offs considerados durante el desarrollo del Termostato IoT Simulado, el cual se integra con Home Assistant.

## 1. El Dispositivo Simulado: Termostato Inteligente
Se eligió simular un **Termostato** porque permite demostrar el manejo de estados complejos (temperatura actual, temperatura objetivo, modos de operación) y cambios dinámicos a lo largo del tiempo (inercia térmica), lo cual es más realista y retador que un simple dispositivo binario (encendido/apagado).

## 2. Stack Tecnológico

### Backend y Motor de Simulación: Golang (Go) + Docker
*   **Decisión:** Se optó por Go para el proceso principal del simulador, empaquetado en un contenedor Docker mediante un *Multi-stage build*.
*   **Justificación:** Go permite manejar eficientemente la concurrencia (el loop de simulación vs el servidor HTTP) usando Gorutinas. Al combinar la compilación de Go en un único binario estático con una imagen base ligera (`alpine` o `scratch`) de Docker, se logra una **portabilidad absoluta** y un despliegue sumamente limpio. Esto cumple de manera óptima el criterio de "fácil de levantar" porque el evaluador solo necesita ejecutar `docker compose up`, sin necesidad de instalar Go ni preocuparse por la arquitectura de su sistema. Además, el `docker-compose` incluye un broker MQTT (Mosquitto) listo para desarrollo.
*   **Trade-offs:** Go requiere un manejo de errores más explícito, pero la ganancia en consumo de recursos y el despliegue mediante Docker justifican la elección, ya que replica de cerca un entorno de producción o de Edge computing moderno.

### Frontend (UI Web): Vanilla HTML/CSS/JS
*   **Decisión:** Interfaz web clásica, sin frameworks como React o Vue.
*   **Justificación:** Mantiene el proyecto ligero y libre de procesos de compilación (build steps) para el frontend. Los archivos estáticos se sirven directamente desde el backend en Go. 
*   **Trade-offs:** Manipular el DOM manualmente en JavaScript puro puede ser engorroso en aplicaciones grandes, pero para la interfaz de un termostato de una sola página, es más que suficiente y garantiza un rendimiento óptimo.

## 3. Integración con Home Assistant

*   **Decisión:** **MQTT con Auto-Discovery**.
*   **Justificación:** Es el estándar *de facto* para la integración de dispositivos IoT locales con Home Assistant. 
    *   **Realismo:** Los dispositivos reales publican su estado y escuchan comandos mediante protocolos ligeros de pub/sub como MQTT. No usan *polling* (consultas periódicas) por HTTP.
    *   **Developer Experience (DX):** Al usar el patrón *Auto-Discovery* (MQTT Discovery), Home Assistant autoconfigura la entidad del termostato basándose en un único mensaje de configuración enviado por el dispositivo al arrancar. Esto elimina la necesidad de que el usuario final edite el archivo `configuration.yaml` de Home Assistant.
*   **Estructura de Tópicos MQTT:**
    *   `homeassistant/climate/thermostat_sim/config` (Descubrimiento / Configuración inicial)
    *   `thermostat_sim/state` (Publicación del estado actual en JSON)
    *   `thermostat_sim/cmd/temp_set` (Suscripción para comandos de temperatura objetivo)
    *   `thermostat_sim/cmd/mode_set` (Suscripción para comandos de modo: off, heat, cool)

## 4. Estructura Interna del Código (Go)
El proyecto sigue una estructura modular estándar en Go para mantener la separación de responsabilidades:
*   `main.go`: Inicialización de servicios (Broker MQTT, Servidor HTTP, Motor de Simulación).
*   `internal/device/`: Lógica de dominio del termostato (estado y simulación térmica).
*   `internal/mqtt/`: Adaptador para la comunicación con el broker MQTT y Home Assistant.
*   `internal/api/`: Controladores para el servidor web y API local.
*   `static/`: Archivos del frontend (HTML, CSS, JS).

## 5. Simulador Físico (Inercia Térmica)
El dispositivo no cambia instantáneamente su temperatura actual para igualar la temperatura objetivo. En su lugar, una *Gorutina* en Go ejecuta un "tick" periódico (ej. cada segundo) que evalúa:
1. El modo actual (heat, cool, off).
2. La diferencia entre la temperatura actual y la objetivo.
3. Aplica un diferencial (delta) para simular el calentamiento o enfriamiento gradual, acercando la temperatura actual al objetivo de forma realista.
