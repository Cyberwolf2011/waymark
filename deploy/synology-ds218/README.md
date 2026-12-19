# Synology NAS (DSM 7.2+ Container Manager) Deployment Guide

Waymark runs as a ~12 MB pure-Go `FROM scratch` container (`CGO_ENABLED=0`, `GOAMD64=v1`) compatible with Intel Celeron J3355 / Linux Kernel 4.4 NAS devices such as the **Synology DS218+**.

1. Copy the standalone `waymark-server` release bundle (from GitHub Releases) into `/volume1/docker/` so you have `/volume1/docker/waymark-server/docker-compose.yml` — or use [docker-compose.yml](docker-compose.yml) directly inside a cloned repository.
2. In **Container Manager → Project → Create**:
   - **Project name:** `waymark-server`
   - **Path:** `/docker/waymark-server`
   - Select **Use existing `docker-compose.yml`** → Start.
3. Open **`http://<YOUR-NAS-IP>:26841/`** in your browser to copy the initial invite code or create your admin account (admin tools work directly over LAN HTTP).
4. Point your HTTPS reverse proxy to `http://<YOUR-NAS-IP>:26841` (no WebSockets required), then open your HTTPS domain to initialize/unlock your E2EE Vault and interactive map (browsers require HTTPS or `localhost` for WebCrypto `crypto.subtle`).
