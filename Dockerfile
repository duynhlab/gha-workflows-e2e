# Same shape as the fleet services: cross-compile on the build host, run on
# alpine.
FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.5-alpine AS builder
ARG TARGETOS TARGETARCH
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS="${TARGETOS:-linux}" GOARCH="${TARGETARCH}" go build -o /app/gha-workflows-e2e ./cmd

FROM alpine:3.24
RUN apk --no-cache upgrade && apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/gha-workflows-e2e .
EXPOSE 8080
ENTRYPOINT ["./gha-workflows-e2e"]
