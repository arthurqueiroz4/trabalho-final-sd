FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/node ./cmd/node \
 && CGO_ENABLED=0 go build -o /out/web ./cmd/web

FROM alpine:3.22
ENV TZ=America/Fortaleza
RUN apk add --no-cache tzdata
COPY --from=build /out/ /usr/local/bin/
EXPOSE 8080
