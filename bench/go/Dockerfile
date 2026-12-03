FROM golang:1.27 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .


FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /srv

COPY --from=build /out/app ./app
COPY --chown=nonroot:nonroot public ./public
COPY --chown=nonroot:nonroot storage ./storage

EXPOSE 8000

ENTRYPOINT ["/srv/app"]
