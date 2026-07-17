
FROM golang:1.23-alpine AS builder



# ENV
ENV GO111MODULE=on
ENV APPDIR=/task-manager


# FS
RUN mkdir -p ${APPDIR}
WORKDIR ${APPDIR}
COPY . ${APPDIR}

RUN ls -lah

RUN go build -mod vendor -ldflags "-s -w" -o /build/app ${APPDIR}/main.go



FROM alpine:3.15

COPY config/config.yml /

COPY --from=builder /build/app /app

CMD ["/app"]