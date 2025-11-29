FROM golang:1.24.3 AS build-stage

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY main.go ./main.go

RUN CGO_ENABLED=0 GOOS=linux go build -v -o /blastoise ./main.go

FROM gcr.io/distroless/base-debian11 AS build-release-stage

WORKDIR /

COPY --from=build-stage /blastoise /blastoise

USER nonroot:nonroot

ENTRYPOINT ["/blastoise"]