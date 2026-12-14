FROM node:22-alpine AS web-build
WORKDIR /src/web
COPY web/package*.json ./
RUN npm install
COPY web/ ./
ARG NUXT_PUBLIC_API_BASE=/
ENV NUXT_PUBLIC_API_BASE=${NUXT_PUBLIC_API_BASE}
RUN npm run generate

FROM golang:1.23-alpine AS server-build
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /out/tcl-remote-care ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=server-build /out/tcl-remote-care /app/tcl-remote-care
COPY --from=web-build /src/web/.output/public /app/public
ENV HTTP_ADDR=:8080
ENV WEB_STATIC_DIR=/app/public
EXPOSE 8080
ENTRYPOINT ["/app/tcl-remote-care"]
