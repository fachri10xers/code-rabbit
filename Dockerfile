# syntax=docker/dockerfile:1

# source: https://docs.docker.com/language/golang/build-images/
FROM golang:1.18 AS build-stage

# Set destination for COPY
WORKDIR /app

# Download Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code. Note the slash at the end, as explained in
COPY ./ ./

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o /auth-server

# # Optional:
# # To bind to a TCP port, runtime parameters must be supplied to the docker command.
# # But we can document in the Dockerfile what ports
# # the application is going to listen on by default.
# # https://docs.docker.com/engine/reference/builder/#expose
# EXPOSE 8080

# # Run
# CMD ["./auth-server"]

# Deploy the application binary into a lean image
FROM gcr.io/distroless/base-debian11

WORKDIR /

COPY --from=build-stage /auth-server /auth-server

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/auth-server"]