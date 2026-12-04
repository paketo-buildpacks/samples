# NGINX Server Sample Application

## Building

```bash
pack build my-nginx-app \
  --buildpack docker.io/paketobuildpacks/web-servers:latest \
  --builder docker.io/paketobuildpacks/ubuntu-noble-builder-buildpackless:latest
```

The sample includes an `nginx.conf`, so the buildpack uses it instead of
generating a default configuration.

## Running

```bash
docker run --tty --env PORT=8080 --publish 8080:8080 my-nginx-app
```

## Viewing

```bash
curl -s localhost:8080
```
