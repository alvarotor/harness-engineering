# Builder and runtime bases are pinned by digest (engineering.md). Update with `docker buildx imagetools inspect`.
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
ENV GOTOOLCHAIN=local CGO_ENABLED=0
WORKDIR /src
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/service

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG VERSION=dev
ENV VERSION=$VERSION
COPY --from=build /out/service /service
USER 65532:65532
EXPOSE 8080 8081
HEALTHCHECK --interval=10s --timeout=2s --retries=3 CMD ["/service","healthcheck"]
ENTRYPOINT ["/service"]
