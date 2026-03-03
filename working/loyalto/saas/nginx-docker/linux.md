docker run \
  --add-host=host.docker.internal:host-gateway \
  -v $(pwd)/nginx.conf:/etc/nginx/nginx.conf \
  -p 80:80 \
  nginx
