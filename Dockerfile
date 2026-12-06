FROM node:24.14.0-alpine AS styles
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ web/
RUN npm run build:css

FROM golang:1.27.4-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/ web/
COPY --from=styles /src/web/static/app.css web/static/app.css
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/ipsyncer ./cmd/ipsyncer \
    && mkdir -p /out/data && chmod 0700 /out/data

FROM scratch AS runtime
COPY --from=build /out/ipsyncer /usr/local/bin/ipsyncer
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build --chown=65532:65532 /out/data /data
USER 65532:65532
ENV IPSYNCER_ADDR=:8080 IPSYNCER_DB_PATH=/data/ipsyncer.db
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/ipsyncer"]
