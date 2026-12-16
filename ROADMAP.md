# Roadmap del Proyecto: 2MOONS: Second Genesis

Este documento detalla el plan de desarrollo para la modernización del PBBG estratégico 2Moons. El proyecto se divide en fases, desde la pre-producción hasta el mantenimiento post-lanzamiento.

---

## Fase 0: Pre-Producción y Arquitectura (Semana 1-2)

*Objetivo: Establecer las bases técnicas y de organización del proyecto.*

- **[Tarea] Configuración del Entorno de Desarrollo:**
  - [ ] Inicializar repositorio Git y configurar ramas (main, develop).
  - [x] Configurar entorno de Go (gestor de dependencias, linter, formateador).
  - [x] Configurar entorno de Frontend (Node.js, SvelteKit).
  - [ ] Crear archivo `docker-compose.yml` para levantar servicios (PostgreSQL, Redis). (Omitido en favor de instalación local).
- **[Tarea] Diseño del Esquema de la Base de Datos (PostgreSQL):**
  - [x] Definir tablas y relaciones para `Usuarios` (cuentas, perfiles).
  - [x] Definir tablas para `Galaxias` (sistemas, planetas, lunas, campos de escombros).
  - [ ] Definir tablas para `Recursos` y `Edificios`.
  - [ ] Definir tablas para `Tecnologías` e `Investigaciones`.
  - [ ] Definir tablas para `Flotas` y `Defensas`.
  - [ ] Definir tablas para `Alianzas`.
- **[Tarea] Diseño de la Arquitectura del Backend (Go):**
  - [x] Estructurar el proyecto en módulos (ej: `internal/game`, `internal/db`, `internal/cache`).
  - [x] Definir las `structs` principales de Go que mapean el esquema de la BD.
  - [ ] Diseñar la API de comunicación (contratos para WebSockets y/o REST).
- **[Tarea] Prototipado de Conectividad:**
  - [x] Crear un servidor WebSocket básico en Go.
  - [x] Crear un cliente SvelteKit/Next.js que se conecte al servidor.
  - [x] Implementar un mensaje de prueba `ping/pong` para verificar la conexión en tiempo real.

---

## Tarea Transversal: Estrategia Anti-Bots

*Objetivo: Implementar un sistema de defensa en profundidad para proteger la integridad del juego.*

- **[Fase 1] Limitación de Tasa (Rate Limiting):** Implementar límites a nivel de API para acciones frecuentes (espiar, atacar, etc.) usando Redis.
- **[Fase 1] CAPTCHA en Puntos Clave:** Añadir reCAPTCHA/hCaptcha en el registro y login.
- **[Fase 2] Análisis de Comportamiento Básico:** Registrar y marcar patrones obvios (ej. acciones 24/7, precisión de relojero).
- **[Fase 3] Ofuscación de API:** Implementar tokens dinámicos para acciones críticas.
- **[Fase 4] Análisis de Comportamiento Avanzado:** Desarrollar herramientas para detectar patrones complejos y análisis de IP.

---

## Fase 1: MVP - El Loop de Juego Principal (Semana 3-8)

*Objetivo: Implementar las mecánicas centrales para que un jugador pueda registrarse, colonizar un planeta y empezar a construir.*

- **[Tarea] Módulo de Autenticación y Usuarios:**
  - [x] Implementar registro de usuarios (con hashing de contraseñas).
  - [x] Implementar la creación del primer planeta para un nuevo usuario.
  - [x] Gestión de sesiones (ej. JWT).
- **[Tarea] Módulo de Visión General y Recursos:**
  - [x] Implementar la lógica de producción de recursos (Metal, Cristal, Deuterio) basada en el nivel de las minas.
  - [ ] Implementar el "tick" de actualización de recursos en el backend.
  - [ ] Enviar la actualización de recursos al frontend vía WebSocket.
  - [ ] Mostrar los recursos y su producción por hora en la interfaz.
- **[Tarea] Módulo de Construcción:**
  - [ ] Implementar la lógica para poner un edificio en la cola de construcción.
  - [ ] Crear el "Event Worker" que lee de Redis los eventos de finalización de construcción.
  - [ ] Al finalizar, actualizar el nivel del edificio en la BD y notificar al cliente.
  - [ ] Mostrar la cola de construcción y la cuenta atrás en la interfaz.
- **[Tarea] Módulo de Tecnologías:**
  - [ ] Implementar la lógica para iniciar una investigación.
  - [ ] Reutilizar el sistema de eventos para gestionar la finalización de investigaciones.
  - [ ] Bloquear construcciones/naves que requieran tecnologías no investigadas.

---

## Fase 2: Combate y Flotas (Semana 9-14)

*Objetivo: Implementar el movimiento de flotas y el sistema de combate, las mecánicas PVP y PVE iniciales.*

- **[Tarea] Módulo de Astillero y Defensas:**
  - [ ] Implementar la construcción de naves y defensas.
  - [ ] Añadir la cola de construcción de unidades a la interfaz.
- **[Tarea] Movimiento de Flotas:**
  - [ ] Implementar la pantalla de Flota para seleccionar naves y destino.
  - [ ] Calcular tiempo de vuelo y consumo de deuterio.
  - [ ] Crear eventos de "llegada de flota" y "regreso de flota" en Redis.
  - [ ] Mostrar las flotas en movimiento en la interfaz.
- **[Tarea] Motor de Combate (Backend):**
  - [ ] Implementar la lógica de resolución de batallas (agrupación por escuadrones).
  - [ ] Generar el reporte de batalla (unidades perdidas, escombros generados).
  - [ ] Implementar las misiones básicas: Atacar, Transportar, Desplegar, Espiar.
- **[Tarea] Sistema de Espionaje:**
  - [ ] Implementar la lógica de espionaje y la probabilidad de ser detectado.
  - [ ] Generar reportes de espionaje.
- **[Tarea] Integración PVE ("El Frente Fronterizo"):**
  - [ ] Generar planetas y flotas "pirata" (IA).
  - [ ] Permitir a los jugadores atacar objetivos PVE sin coste de "Puntos de Comando".
  - [ ] Implementar el sistema de botín (loot).

---

## Fase 3: Características Sociales y de Juego Avanzado (Semana 15-20)

*Objetivo: Añadir sistemas que fomenten la interacción entre jugadores y la estrategia a largo plazo.*

- **[Tarea] Módulo de Alianzas:**
  - [ ] Crear, unirse y abandonar alianzas.
  - [ ] Implementar roles y permisos dentro de la alianza.
  - [ ] Implementar chat de alianza.
  - [ ] Implementar ataques coordinados (SAC).
- **[Tarea] Sistema de Eras Galácticas:**
  - [ ] Implementar el bloqueo de tecnologías/unidades basado en la era actual del servidor.
  - [ ] Crear el trigger para avanzar de era (tiempo o puntos globales).
- **[Tarea] Sistema de "Puntos de Comando":**
  - [ ] Implementar el recurso "PC" y su regeneración diaria.
  - [ ] Restar PC al realizar acciones PVP (atacar, espiar).
- **[Tarea] Sistema de Oficiales y Especialización:**
  - [ ] Diseñar e implementar el árbol de talentos (Gremio Minero, Alto Mando, etc.).
  - [ ] Implementar las habilidades activas y pasivas correspondientes.
- **[Tarea] Mensajería y Notificaciones:**
  - [ ] Sistema de mensajes privados entre jugadores.
  - [ ] Notificaciones push (PWA) para eventos críticos (ataque inminente).

---

## Fase 4: Pulido, Pruebas y Lanzamiento (Semana 21-24)

*Objetivo: Preparar el juego para el lanzamiento, asegurando su estabilidad y calidad.*

- **[Tarea] Pruebas Alfa (Internas):**
  - [ ] Realizar pruebas de carga para el motor de combate y el servidor de eventos.
  - [ ] Identificar y corregir cuellos de botella.
  - [ ] Testear exhaustivamente todas las mecánicas de juego.
- **[Tarea] Pruebas Beta (Cerradas):**
  - [ ] Invitar a un grupo selecto de jugadores.
  - [ ] Recopilar feedback sobre el balance, la jugabilidad y los bugs.
  - [ ] Iterar sobre el feedback y realizar ajustes.
- **[Tarea] Implementación de Monetización:**
  - [ ] Integrar la suscripción "Cuenta Commander".
  - [ ] Desarrollar la tienda de cosméticos (si aplica para la v1).
- **[Tarea] Preparación para el Despliegue:**
  - [ ] Configurar el servidor de producción.
  - [ ] Escribir scripts de despliegue y migración de base de datos.
  - [ ] Configurar sistema de backups.
- **[Tarea] Lanzamiento Oficial (v1.0).**

---

## Fase 5: Post-Lanzamiento y Operación (Continuo)

*Objetivo: Mantener el juego, gestionar la comunidad y desarrollar nuevo contenido.*

- **[Tarea] Mantenimiento y Soporte:**
  - [ ] Monitorización de servidores.
  - [ ] Corrección de bugs reportados por la comunidad.
  - [ ] Soporte técnico a jugadores.
- **[Tarea] Gestión de la Comunidad:**
  - [ ] Comunicación activa (Discord, foros).
  - [ ] Organización de eventos.
- **[Tarea] Desarrollo de Contenido Futuro:**
  - [ ] Implementar el "Sector Cero" y la victoria de temporada.
  - [ ] Añadir nuevas naves, edificios o mecánicas.
  - [ ] Planificar y lanzar nuevas temporadas.
- **[Tarea] Administración del Juego:**
  - [ ] Desarrollar herramientas de administración (panel para GMs).
  - [ ] Gestionar baneos y resolver disputas.
