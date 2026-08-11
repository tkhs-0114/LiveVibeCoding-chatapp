FROM nginx:alpine

# ローカル動作確認用(compose.override.yml)の自己署名証明書生成に使用
RUN apk add --no-cache openssl

COPY ../nginx/.htpasswd /etc/nginx/.htpasswd
COPY ../nginx/nginx.conf /etc/nginx/conf.d/default.conf
COPY ../nginx/blacklist.conf /etc/nginx/blacklist.conf
