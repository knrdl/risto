FROM docker.io/golang:1.27.5-alpine3.25 AS executable_builder

WORKDIR /usr/src/app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /risto .


FROM scratch

WORKDIR /
EXPOSE 8080/tcp

# provide example data if no volume is mounted
COPY data /data
VOLUME [ "/data" ]

COPY --from=executable_builder --chmod=0555 --chown=0:0 /risto /risto
COPY --chmod=0444 www /www

ENV RISTO_DATA_DIR=/data
ENV RISTO_WWW_DIR=/www

CMD [ "/risto" ]
