FROM golang:1.17.1-alpine3.14 AS build
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY apps apps
COPY kit kit
COPY domain domain
COPY contract contract
COPY svc svc
ARG APP
RUN go build -trimpath -ldflags="-s -w" -o /out/app ./apps/${APP}

FROM build AS test
COPY flow flow
CMD ["go", "test", "-count=1", "./..."]

FROM alpine:3.14 AS service
RUN addgroup -S -g 10001 app && adduser -S -u 10001 -G app app
COPY --from=build /out/app /usr/local/bin/app
USER app
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=15s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/usr/local/bin/app"]

FROM service AS edge
COPY --chown=app:app ui /srv/ui
ENV PAGE_DIR=/srv/ui
