FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src
COPY . .

ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -o /out/magpie-lens .

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/magpie-lens /usr/local/bin/magpie-lens
ENV LISTEN_ADDR=0.0.0.0:8093
EXPOSE 8093
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/magpie-lens"]
