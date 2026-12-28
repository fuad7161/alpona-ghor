FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /alpona-ghor .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates && mkdir /cache && chown nobody /cache
COPY --from=build /alpona-ghor /alpona-ghor
COPY seed /seed
ENV MEDIA_CACHE_DIR=/cache SEED_DIR=/seed
USER nobody
EXPOSE 8084
CMD ["/alpona-ghor"]
