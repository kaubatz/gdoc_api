#!/usr/bin/env bash
# Prepara a VPS (Ubuntu/Debian) para o deploy do gdoc-api. Rodar como root; pode rodar de novo.
# uso: bash setup-vps.sh <usuario> <dominio> "<chave publica ssh>"
# HOST_PORT (opcional, padrão 5002) precisa ser igual à variable HOST_PORT do GitHub.
set -euo pipefail

U=${1:?informe o usuario de deploy}
DOMAIN=${2:?informe o dominio}
PUBKEY=${3:?informe a chave publica ssh}
PORT=${HOST_PORT:-5002}

[ "$(id -u)" -eq 0 ] || { echo "rode como root"; exit 1; }

apt-get update -y
apt-get install -y podman nginx certbot python3-certbot-nginx

# usuário com home própria; install -d também corrige dono/permissão de pastas que já existem
id "$U" >/dev/null 2>&1 || useradd -m -s /bin/bash "$U"
H=$(getent passwd "$U" | cut -d: -f6)
install -d -o "$U" -g "$U" -m 755 "$H" "$H/.config"
install -d -o "$U" -g "$U" -m 700 "$H/.ssh"
touch "$H/.ssh/authorized_keys"
grep -qxF "$PUBKEY" "$H/.ssh/authorized_keys" || echo "$PUBKEY" >> "$H/.ssh/authorized_keys"
chown "$U:$U" "$H/.ssh/authorized_keys"
chmod 600 "$H/.ssh/authorized_keys"

# podman sem root: mantém o container vivo sem sessão aberta e após reboot
loginctl enable-linger "$U"

SITE=/etc/nginx/sites-available/gdoc-api
CERT=/etc/letsencrypt/live/$DOMAIN

# 1ª vez: site só na porta 80 para o certbot validar o domínio
if [ ! -f "$CERT/fullchain.pem" ]; then
  cat > "$SITE" <<EOF
server {
    listen 80;
    listen [::]:80;
    server_name $DOMAIN;
}
EOF
  ln -sf "$SITE" /etc/nginx/sites-enabled/gdoc-api
  nginx -t
  systemctl reload nginx
  certbot certonly --nginx -d "$DOMAIN" --non-interactive --agree-tos --register-unsafely-without-email \
    --deploy-hook "systemctl reload nginx"
fi

# site final com SSL; o certbot renova sozinho e recarrega o nginx pelo deploy-hook
cat > "$SITE" <<EOF
server {
    listen 80;
    listen [::]:80;
    server_name $DOMAIN;
    return 301 https://\$host\$request_uri;
}

server {
    listen 443 ssl;
    listen [::]:443 ssl;
    server_name $DOMAIN;

    ssl_certificate     $CERT/fullchain.pem;
    ssl_certificate_key $CERT/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:$PORT;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$http_cf_connecting_ip;
        proxy_set_header X-Forwarded-For \$http_cf_connecting_ip;
        proxy_set_header X-Forwarded-Proto https;
    }
}
EOF
ln -sf "$SITE" /etc/nginx/sites-enabled/gdoc-api
nginx -t
systemctl reload nginx

echo "ok: usuario $U, site https://$DOMAIN -> 127.0.0.1:$PORT"
