#!/usr/bin/env bash
set -e

cd "$(dirname "$0")"

# ── Verificar Docker ──────────────────────────────────────────────
if ! docker info > /dev/null 2>&1; then
    echo "ERROR: Docker no esta corriendo. Inicialo primero."
    exit 1
fi

# ── Levantar contenedores ────────────────────────────────────────
echo "Levantando contenedores..."
docker compose up --build -d

# ── Esperar backend ──────────────────────────────────────────────
echo "Esperando backend..."
for i in $(seq 1 30); do
    if curl -sf http://localhost:8080/health > /dev/null 2>&1; then
        echo "Backend listo"
        break
    fi
    if [ "$i" -eq 30 ]; then
        echo "ERROR: Backend no respondio en 30 segundos"
        docker compose logs backend --tail 20
        exit 1
    fi
    sleep 1
done

# ── Abrir navegador ─────────────────────────────────────────────
echo "Abriendo dashboard en http://localhost:8080 ..."
case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*) start http://localhost:8080 ;;
    Darwin)               open http://localhost:8080 ;;
    *)                    xdg-open http://localhost:8080 2>/dev/null || echo "Abre manualmente: http://localhost:8080" ;;
esac

# ── Mostrar logs ─────────────────────────────────────────────────
echo ""
echo "Sistema corriendo. Logs en vivo (Ctrl+C para salir de logs):"
echo "───────────────────────────────────────────────────────────"
docker compose logs -f
