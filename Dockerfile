FROM golang:1.25.0-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG APP
RUN CGO_ENABLED=0 go build -p 2 -trimpath -o /app ./cmd/${APP}

FROM alpine:3.22
RUN adduser -D app
USER app
COPY --from=build /app /app
COPY --from=build /src/config*.yaml /
COPY --from=build /src/internal/pb/swagger /internal/pb/swagger
ENTRYPOINT ["/app"]
