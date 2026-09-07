# Arquitectura Inicial

## Objetivo

Construir una plataforma web de chat con un monolito modular en Go, un frontend
Next.js y persistencia PostgreSQL. Las aplicaciones Java/Swing se mantienen como
legado durante la migracion.

## Limites

- `backend/`: HTTP, autenticacion, dominio, WebSocket y persistencia.
- `frontend/`: experiencia web, estado de sesion, consultas HTTP y conexion WebSocket.
- `backend/migrations/`: esquema versionado de PostgreSQL.
- `backend/queries/`: consultas fuente para sqlc.
- `action-server/` y `action-client/`: implementacion anterior, sin cambios en esta fase.

## Reglas

- Los handlers de transporte no contienen reglas de negocio.
- PostgreSQL es la fuente de verdad del historial.
- Redis se incorporara despues de validar el flujo de una instancia.
- MCP solo podra llamar servicios de dominio y nunca acceder directamente a datos.
- Toda operacion administrativa debe producir un evento de auditoria.
