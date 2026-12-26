# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:24-alpine AS frontend
WORKDIR /build/frontend
RUN npm install -g pnpm@10
COPY src/frontend/package.json src/frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY src/frontend/ ./
RUN pnpm build

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS backend
ARG TARGETOS
ARG TARGETARCH
WORKDIR /build
COPY src/backend/go.mod src/backend/go.sum ./src/backend/
RUN cd src/backend && go mod download
COPY src/backend/ ./src/backend/
COPY --from=frontend /build/frontend/dist ./src/backend/web/dist
RUN cd src/backend && CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
    go build -trimpath -ldflags="-s -w -X dingdong-pipeline-range/backend/internal/buildinfo.Mode=prod" -o /out/dingdong-pipeline-range .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 app \
    && adduser -S -u 10001 -G app app
COPY --from=backend /out/dingdong-pipeline-range /usr/local/bin/dingdong-pipeline-range
USER 10001:10001
EXPOSE 18090
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:18090/api/lab/health > /dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/dingdong-pipeline-range"]
CMD ["serve", "--host", "0.0.0.0", "--port", "18090"]
