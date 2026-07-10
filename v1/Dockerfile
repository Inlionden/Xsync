# ---- build stage ----
FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o xsync .

# ---- run stage (tiny final image) ----
FROM alpine:latest
WORKDIR /app
COPY --from=build /app/xsync .
COPY sim.yaml .
COPY examples ./examples
EXPOSE 8080
# default runs sim.yaml; override e.g.  docker run xsync examples/todo.yaml
ENTRYPOINT ["./xsync"]
