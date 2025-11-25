# Chatty

Chatty allows users to communicate with chat groups (hubs). They can be private or public. User can decide to choose the security of hub.

## Features
- CRUD of hubs, users
- If you are using this project in first time, you should create hub via postman or any other tools to use this project.
- All messages are storing in database temporally, not in the cache. 
- Added authentication service

### Usage Routes:

```
Routes

GET "/metrics"
GET "/healthz"

Hubs
GET "/hubs" 
POST "/hubs"
POST "/hubs/:hubId/join"
GET "/ws/:hubId"
DELETE "/hubs/:hubId"

Authentication
POST "/register"
POST "/login"

```

Use this command for deploy:

```bash
docker compose up --build
```