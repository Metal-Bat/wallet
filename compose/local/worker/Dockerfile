FROM golang:1.25-bookworm AS builder

WORKDIR /app

RUN apt-get update && apt-get install --no-install-recommends -y curl \
    && curl -sSfL https://raw.githubusercontent.com/cosmtrek/air/master/install.sh | sh -s -- -b /usr/local/bin

COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/ ./
RUN go build -o worker ./cmd/worker

FROM golang:1.25-bookworm AS runner

WORKDIR /app

RUN apt-get purge -y --auto-remove -o APT::AutoRemove::RecommendsImportant=false
RUN rm -rf /var/lib/apt/lists/*

RUN groupadd --gid 1000 dev-user \
    && useradd --uid 1000 --gid dev-user --shell /bin/bash --create-home dev-user

USER dev-user

COPY ./src ./src

COPY ./compose/local/worker/.air.toml /.air.toml

COPY --chmod=0755 ./compose/local/worker/start /start

ENTRYPOINT ["/start"]
