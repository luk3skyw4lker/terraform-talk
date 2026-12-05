# Imagem do agente. Contexto do build: raiz do repositório.
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY src ./src
RUN CGO_ENABLED=0 go build -o /out/agent ./src/agent

FROM gcr.io/distroless/static-debian12
COPY --from=builder /out/agent /agent
EXPOSE 8080
CMD ["/agent"]
