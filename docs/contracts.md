# Contratos Del MVP

## REST

La API se publica bajo `/api/v1`.

### Salud

`GET /health` y `GET /ready` devuelven:

```json
{
  "status": "ok",
  "time": "2026-01-01T12:00:00Z"
}
```

### Autenticacion prevista

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`

### Salas previstas

- `GET /api/v1/rooms`
- `POST /api/v1/rooms`
- `POST /api/v1/rooms/{roomID}/members`
- `GET /api/v1/rooms/{roomID}/messages?cursor=...`

## WebSocket

La conexion prevista sera `wss://host/api/v1/rooms/{room_id}/ws` en produccion y
`ws://localhost:8080/api/v1/rooms/{room_id}/ws` en desarrollo. El acceso
requerira una sesion autenticada.

### Cliente a servidor

```json
{
  "type": "message.send",
  "request_id": "uuid",
  "room_id": "uuid",
  "body": "Hola"
}
```

### Servidor a cliente

```json
{
  "type": "message.created",
  "event_id": "uuid",
  "room_id": "uuid",
  "message": {
    "id": "uuid",
    "sender_id": "uuid",
    "body": "Hola",
    "created_at": "2026-01-01T12:00:00Z"
  }
}
```

Los errores deben incluir `type`, `request_id`, `code` y un mensaje seguro para el
cliente. Los payloads tendran limites de tamano y frecuencia.
