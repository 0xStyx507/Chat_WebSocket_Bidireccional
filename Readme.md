# Chat WebSocket Bidireccional con Spring Boot

Proyecto de la asignatura **Programación III** que implementa una comunicación **cliente ↔ servidor** mediante **WebSocket**. Incluye dos aplicaciones independientes con interfaz gráfica al estilo clásico, desarrolladas con **Spring Boot 3.2.5**, **Java 17** y **Lombok**.

---

## Estructura del repositorio
```
.
├── action-server # Servidor WebSocket con GUI
└── action-client # Cliente WebSocket con GUI
```
Ambos proyectos son **independientes** y se ejecutan por separado.
**Comunicación**: el cliente envía una *acción* y el servidor responde; además ambos pueden intercambiar mensajes de texto libre en tiempo real.

---

## Tecnologías utilizadas

- **Java 17**
- **Spring Boot 3.2.5** (WebSocket)
- **Lombok** (para reducción de boilerplate)
- **Swing** (interfaces de usuario)
- **Jackson** (serialización JSON)
- **Maven** (gestión de dependencias)

---

## Requisitos previos

- **JDK 17** o superior
- **Maven 3.8+** (incluido en IntelliJ)
- **IntelliJ IDEA** (recomendado) con:
    - Plugin de **Lombok** instalado y activado
    - **Annotation Processing** habilitado (`Settings > Build > Compiler > Annotation Processors > "Enable annotation processing"`)

---

## Configuración

### Servidor (`action-server`)

Archivo: `action-server/src/main/resources/application.properties`

```properties
server.port=8080
spring.main.headless=false
```
- Solo necesita elegir el puerto (por defecto 8080).
- `headless=false` es obligatorio para que la ventana Swing se muestre.

### Cliente (`action-client`)
Archivo: `action-client/src/main/resources/application.properties`

```properties
spring.main.web-application-type=none
spring.main.headless=false
ws.server.host=192.168.100.1  # ← CAMBIAR por la IP del servidor
ws.server.port=8080
ws.server.path=/action
```
- **Importante**: debes colocar la **dirección IP real** de la máquina donde se ejecuta el servidor.
- Si el servidor está en la misma máquina se puede usar `localhost`.

## **Cómo ejecutar**

### **1. Iniciar el servidor**

En la carpeta `action-server`:

```bash


mvn spring-boot:run
```

O desde IntelliJ ejecutando la clase `ActionServerApplication`.

**Al arrancar se abrirá una ventana** y en la consola verás las direcciones IP disponibles.

### **2. Iniciar el cliente**

En la carpeta `action-client`:

```bash


mvn spring-boot:run
```

O desde IntelliJ ejecutando `ActionClientApplication`.

Se abrirá una ventana similar. Si la IP es correcta y el servidor está en marcha, mostrará **"● Conectado"**.

---

## **Protocolo de comunicación**

| **Dirección** | **Formato** | **Ejemplo** |
| --- | --- | --- |
| Cliente → Servidor (petición) | `{"action": "texto"}` | `{"action": "TIME"}` |
| Servidor → Cliente (respuesta automática) | `{"response": "texto", "timestamp": "..."}` | `{"response": "Hora del servidor: 14:35:10", "timestamp": "2025-04-24T14:35:10"}` |
| Servidor → Cliente (mensaje libre) | `{"response": "[Servidor]: mensaje", "timestamp": "..."}` | `{"response": "[Servidor]: Hola a todos", ...}` |

### **Acciones predefinidas reconocidas por el servidor**

| **Acción** | **Respuesta del servidor** |
| --- | --- |
| `TIME` | Hora actual del servidor |
| `DATE` | Fecha actual |
| `HELLO` | Saludo de cortesía |
| cualquier otro texto | Eco: "El servidor recibió: <texto>" |

Además, el operador del servidor puede escribir directamente en su ventana y enviar mensajes a **todos los clientes** conectados.

---

## **Descripción de las interfaces**

Ambas ventanas reproducen el **clásico diseño de conversación Messenger**:

- Barra superior con el nombre del contacto y estado.
- Área de mensajes con fondo azul claro y formato `[hora] Remitente: texto`.
- Campo de texto inferior y botón **Enviar** (también se puede pulsar Enter).
- Indicador de conexión en tiempo real.

---

## **Solución de problemas comunes**

1. **Error `java.awt.HeadlessException`**

   Asegurarse de tener `spring.main.headless=false` y que la aplicación se ejecute en un entorno con entorno gráfico (no vía SSH sin X11).

2. **El cliente no se conecta**
    - Verificar que el servidor esté corriendo y que el firewall permita el puerto 8080.
    - Revisar que la IP en `application.properties` del cliente sea la correcta (usar la que aparece en los logs del servidor al iniciar).
3. **Errores de compilación con Lombok (`cannot find symbol log`, constructores, etc.)**
    - Instalar el plugin de Lombok en IntelliJ.
    - Activar el procesamiento de anotaciones (`Enable annotation processing`).
    - Hacer `Rebuild Project`.
4. **No se ven los mensajes en la GUI**
    - Ambas ventanas deben estar visibles (el hilo de Swing debe estar activo).
    - Los logs en consola del servidor muestran las acciones recibidas, lo que confirma que la comunicación funciona.

---

## **Funcionalidades implementadas**

-  Comunicación WebSocket bidireccional.
-  Interfaz gráfica retro (servidor y cliente).
-  Envío y recepción de mensajes de texto libre.
-  Respuesta automática a acciones predefinidas.
-  Broadcast desde el servidor a todos los clientes.
-  Indicador de estado y número de clientes conectados.
-  Código limpio y documentado con Lombok y buenas prácticas.
-  Configuración externa mediante `application.properties`.

---

## **Entrega académica**

Proyecto desarrollado como práctica de **Programación III**.

Cumple con el requisito mínimo de intercambiar **una petición de acción** y su **respectiva respuesta**, ampliado a una conversación en tiempo real con múltiples clientes.