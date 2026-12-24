For the backend-dummy:

1. GET /echo
2. GET /health
3. GET /slow?ms=2000 -> for timeout simulation
4. GET /status?code=500
5. GET /events -> testing Server-Sent Events and WebSocket

Basic CRUD Endpoints

1. /notes or /items (GET, POST, PUT, DELETE)