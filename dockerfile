FROM nginx:alpine

# HTTPS用の自己署名証明書を生成（本番では正式な証明書に差し替えること）
RUN apk add --no-cache openssl \
    && mkdir -p /certs \
    && openssl req -x509 -nodes -days 3650 \
        -newkey rsa:2048 \
        -keyout /certs/server.key \
        -out /certs/server.crt \
        -subj "/CN=localhost"

COPY ../nginx/.htpasswd /etc/nginx/.htpasswd
COPY ../nginx/nginx.conf /etc/nginx/conf.d/default.conf