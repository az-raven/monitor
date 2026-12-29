FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25 AS build

LABEL "org.opencontainers.image.source"="https://github.com/az-raven/monitor"
LABEL "org.opencontainers.image.description"="stupid-simple single-URL status monitoring system"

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

# copy static stuff over
COPY --chown=nonroot:nonroot static/ /monitor/static/
COPY --chown=nonroot:nonroot templates/ /monitor/templates/

# copy built binary
COPY --from=build --chown=nonroot:nonroot /monitor/monitor /monitor/monitor

ENV GIN_MODE=release

USER nonroot

WORKDIR /monitor/

ENTRYPOINT [ "/monitor/monitor" ]
