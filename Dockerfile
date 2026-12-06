FROM golang:1-alpine AS build-go

WORKDIR /app

COPY go.mod .
COPY go.sum .
RUN go mod download

COPY server server
RUN mkdir -p ./bin && \
  go generate -v ./... && \
  go build -v -o ./bin -ldflags="-s -w" ./...

RUN chmod +x ./bin/server

FROM node:lts-alpine AS build-js

WORKDIR /app

COPY package.json .
COPY yarn.lock .
RUN npm install --global yarn@1 && \
  echo 'network-timeout 600000' > .yarnrc && \
  yarn --frozen-lockfile

COPY .env .
COPY tsconfig.json .
COPY public public

COPY server/api/api-specification.yml server/api/api-specification.yml
RUN mkdir -p src && \
  yarn generate

COPY src src
RUN yarn build

FROM alpine:3 AS libs

ARG SERVICE_VERSION

RUN apk update && \
  apk add --no-cache ca-certificates libc6-compat && \
  rm -rf /var/cache/apk/*

# FROM scratch

LABEL org.opencontainers.image.source=https://github.com/rtfpessoa/roodle
LABEL org.opencontainers.image.description="Roodle is a simple application that allows you to schedule group event with other people."
LABEL org.opencontainers.image.licenses=MIT

WORKDIR /app

COPY --from=build-go --chmod=0755 /app/bin/server /app/bin/server
COPY --from=build-go /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build-js /app/resources /app/resources

USER 65532:65532

EXPOSE 8080

CMD [ "/app/bin/server" ]
