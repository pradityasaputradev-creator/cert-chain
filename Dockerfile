FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /node ./cmd/node

FROM alpine:3.21
WORKDIR /app
COPY --from=build /node /usr/local/bin/node
COPY configs ./configs
ENV CERTCHAIN_DOCKER=1
ENTRYPOINT ["node"]
