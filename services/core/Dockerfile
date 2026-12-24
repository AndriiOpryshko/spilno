# The core API: a static binary (migrations embedded) on a small non-root image.
FROM golang:1.27.3-alpine@sha256:fa3d596898d9f126af7c01d14ee7597bab3f39cccf392ef36b69fe77cd681f18 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags='-s -w' -o /out/api ./cmd/api

FROM alpine:3.22.4@sha256:310c62b5e7ca5b08167e4384c68db0fd2905dd9c7493756d356e893909057601
COPY --from=build /out/api /usr/local/bin/api
USER 10001:10001
EXPOSE 8080
CMD ["/usr/local/bin/api"]
