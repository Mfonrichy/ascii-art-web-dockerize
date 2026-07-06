FROM golang:1.26.4-alpine AS builder

LABEL authors="Goodness Iroegbu, Lovette Duke, Racheal Mfon"
LABEL version="1.0"
LABEL description="ASCII Art Web Dockerized Application"

WORKDIR /app


COPY . .

RUN go build -o ascii-art .


FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/ascii-art .
COPY --from=builder /app/template ./template
COPY --from=builder /app/static ./static
COPY --from=builder /app/banners ./banners

EXPOSE 8080

CMD ["./ascii-art"]