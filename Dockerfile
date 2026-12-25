FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/cmms ./cmd/cmms

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /data
COPY --from=build /out/cmms /cmms
ENV CMMS_ADDR=:8080
ENV CMMS_DATA=/data
ENV CMMS_SEED_DEMO=true
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/cmms"]
