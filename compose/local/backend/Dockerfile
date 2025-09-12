FROM golang:1.25-bookworm

ARG APP_HOME=/app

WORKDIR ${APP_HOME}

RUN apt-get update && apt-get install -y \
    curl \
    sudo \
    vim \
    git \
    && curl -sSfL https://raw.githubusercontent.com/cosmtrek/air/master/install.sh | sh -s -- -b /usr/local/bin

RUN groupadd --gid 1000 dev-user \
    && useradd --uid 1000 --gid dev-user --shell /bin/bash --create-home dev-user \
    && echo dev-user ALL=\(root\) NOPASSWD:ALL > /etc/sudoers.d/dev-user \
    && chmod 0440 /etc/sudoers.d/dev-user

RUN apt-get purge -y --auto-remove -o APT::AutoRemove::RecommendsImportant=false \
    && rm -rf /var/lib/apt/lists/*

COPY ./go.mod ./go.sum ./
RUN go mod download

COPY ./src/ ./

CMD ["air", "-c", ".air.toml"]
