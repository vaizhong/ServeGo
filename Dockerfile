FROM node:22-alpine AS frontend
WORKDIR /build/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26.12-alpine AS backend
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/embed.go
COPY --from=frontend /build/web/dist web/dist
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /servego ./cmd/servego

FROM alpine:3.23
ARG VERSION=dev
LABEL org.opencontainers.image.title="ServeGo" \
      org.opencontainers.image.description="Self-hosted VPS inventory and renewal ledger" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.licenses="MIT"
RUN apk add --no-cache ca-certificates && addgroup -g 10001 servego && adduser -D -H -u 10001 -G servego servego
COPY --from=backend /servego /usr/local/bin/servego
COPY LICENSE THIRD_PARTY_NOTICES.txt /usr/share/licenses/servego/
USER 10001:10001
WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/servego"]
