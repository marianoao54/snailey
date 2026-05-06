# Guía de Despliegue de Snailey Walker

## 1. Requisitos Previos (VPS)
- Un VPS (DigitalOcean, AWS EC2, Linode, etc.) con Ubuntu 22.04 LTS o superior.
- Al menos 2GB de RAM recomendados.
- Puertos abiertos: `80` (HTTP), `443` (HTTPS), y `22` (SSH).
- Dominio `snaileywalker.com` (y sus subdominios `www` y `api`) apuntando a la IP pública del VPS mediante registros A.

## 2. Preparación Inicial del VPS
Conéctate por SSH a tu VPS:
```bash
ssh root@tu_ip_publica
```

Instala Docker y Docker Compose:
```bash
# Instalar dependencias
apt-get update
apt-get install -y ca-certificates curl gnupg

# Agregar GPG key oficial de Docker
install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | gpg --dearmor -o /etc/apt/keyrings/docker.gpg
chmod a+r /etc/apt/keyrings/docker.gpg

# Configurar el repositorio
echo \
  "deb [arch="$(dpkg --print-architecture)" signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
  "$(. /etc/os-release && echo "$VERSION_CODENAME")" stable" | \
  tee /etc/apt/sources.list.d/docker.list > /dev/null

# Instalar Docker Engine
apt-get update
apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
```

## 3. Configuración de Archivos
Crea el directorio de la aplicación:
```bash
mkdir -p /opt/snaileywalker
cd /opt/snaileywalker
```

Copia o transfiere a este directorio los siguientes archivos desde tu repositorio local (`/ops`):
1. `docker-compose.prod.yml`
2. `Caddyfile`
3. Un archivo `.env` con las variables de entorno de producción:

```env
# .env file en /opt/snaileywalker/.env
DB_USER=postgres
DB_PASSWORD=una_password_segura
DB_NAME=snaileywalker
JWT_PRIVATE_KEY_PATH=/app/secrets/jwt_es256_private.pem
```

Crea el directorio de secretos y genera la clave JWT:
```bash
mkdir -p secrets
chmod 700 secrets

# Generar clave ES256 para JWT
openssl ecparam -name prime256v1 -genkey -noout -o secrets/jwt_es256_private.pem
chmod 600 secrets/jwt_es256_private.pem

# Copiar credenciales FCM (Firebase Admin SDK key — NUNCA subir a GitHub)
cp /ruta/a/fcm-credentials.json secrets/fcm-credentials.json
chmod 600 secrets/fcm-credentials.json
```

> **IMPORTANTE:** La clave JWT debe ser persistente. Si la perdés, todos los tokens emitidos (sesiones de clientes y admins) se invalidan. Incluí `secrets/` en tus backups.

## 4. Configurar GitHub Actions (CD)
Para automatizar los despliegues, ve a tu repositorio en GitHub -> Settings -> Secrets and variables -> Actions y agrega:

- `VPS_HOST`: La IP pública de tu VPS.
- `VPS_USER`: `root` (o el usuario con permisos docker).
- `VPS_SSH_KEY`: Tu clave privada SSH (`~/.ssh/id_rsa`) que permite acceso al VPS.

## 5. Primer Despliegue Manual
Antes de que GitHub Actions funcione por primera vez, debes levantar la base de datos y correr las migraciones (opcionalmente).

```bash
docker compose -f docker-compose.prod.yml pull
docker compose -f docker-compose.prod.yml up -d
```

*(Las migraciones de Goose y el seeder inicial de sqlc deben correrse apuntando a la base de datos recién levantada si es la primera vez).*

## 6. Siguientes Despliegues
A partir de este punto, cualquier push a la rama `main` de GitHub compilará automáticamente las nuevas imágenes de Docker, las subirá a GHCR y ejecutará el reinicio en el VPS gracias al archivo `.github/workflows/deploy.yml`.
