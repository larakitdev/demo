# The Larakit demo in one small image. Set APP_KEY and APP_URL where it runs; the data lives in the
# container and starts over every hour, so it needs no volume.

# The panel's pages are drawn by the app's own Vite and React frontend, built into public/build.
FROM node:24-alpine AS frontend
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOWORK=off go build -trimpath -ldflags="-s -w" -o /demo .

FROM alpine:3
RUN adduser -D -h /app demo && apk add --no-cache ca-certificates tzdata
USER demo
WORKDIR /app
COPY --from=build /demo /usr/local/bin/demo
# The server sends public/ from the folder it runs in.
COPY --from=frontend --chown=demo /src/public ./public
ENV APP_ENV=production \
    DATABASE_URL=sqlite:demo.sqlite \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8765 \
    LARAKIT_DEMO_PROXIES=10.0.0.0/8,172.16.0.0/12,192.168.0.0/16
EXPOSE 8765
CMD ["sh", "-c", "demo migrate --force && exec demo serve"]
