FROM golang:1.25 AS api-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/api ./cmd/api
COPY pkg ./pkg
RUN CGO_ENABLED=0 go build -o /api-server ./cmd/api

FROM node:20-slim
RUN apt-get update && apt-get install -y --no-install-recommends ghostscript libjpeg-turbo-progs && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=api-build /api-server ./api-server
COPY web-ui ./web-ui
RUN cd web-ui && npm ci && npm run build
RUN mkdir -p uploads compressed && chmod -R 777 /app
CMD ["sh", "-c", "./api-server & cd web-ui && npx next start -p ${PORT:-10000}"]
