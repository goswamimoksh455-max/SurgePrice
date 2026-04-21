// FILE: api/internal/handlers/ws_handler.go
// TODO: Implement WebSocket handler for live surge push updates.
//
// Implementation plan:
//   1. Accept WebSocket upgrade via gorilla/websocket
//   2. Subscribe to Redis pub/sub on "surge:updates" channel
//   3. Push surge updates to connected clients in real-time
//   4. Support cell-specific subscriptions via H3 cell ID filters
//
// For now, the UI polls the REST API every 5 seconds.
package handlers
