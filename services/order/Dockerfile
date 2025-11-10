FROM golang:1.22-alpine AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o app

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/app /app/app
CMD ["/app/app"]
