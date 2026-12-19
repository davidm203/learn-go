FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /learn-go .

FROM alpine:3.22
WORKDIR /app
COPY --from=build /learn-go ./learn-go
COPY templates ./templates
COPY static ./static
ENV ADDR=:8080
EXPOSE 8080
CMD ["./learn-go"]
