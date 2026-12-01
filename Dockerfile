FROM golang:1.23-alpine AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /gdoc-api .

FROM alpine:3.20
RUN adduser -D -u 10001 app \
    && mkdir -p /data/documentos && chown app /data/documentos
# PDFs enviados; monte um volume aqui para não perder os arquivos ao recriar o container
ENV STORAGE_LOCAL_PATH=/data/documentos
VOLUME /data/documentos
USER app
COPY --from=build /gdoc-api /usr/local/bin/gdoc-api
EXPOSE 3000
ENTRYPOINT ["gdoc-api"]
