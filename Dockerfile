FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25 AS build

WORKDIR /monitor

ARG TARGETOS
ARG TARGETARCH

# set up env
ENV CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH}

# install deps
COPY go.mod go.sum ./
RUN go mod download

# copy src
COPY *.go /monitor/

RUN go build -o monitor .

FROM gcr.io/distroless/base-debian12 AS image

WORKDIR /monitor

RUN addgroup -S monitor \
 && adduser -S -G monitor -H -s /sbin/nologin monitor

# copy static stuff over
COPY --chown=monitor:monitor static/ /monitor/static/
COPY --chown=monitor:monitor templates/ /monitor/templates/

# copy built binary
COPY --from=build --chown=monitor:monitor /monitor/monitor /monitor/monitor

ENV GIN_MODE=release

USER monitor

WORKDIR /monitor/

ENTRYPOINT [ "/monitor/monitor" ]
