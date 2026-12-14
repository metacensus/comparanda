# Built with the repository's root as its context:
#   docker build -f operant/extractpaper/sandbox.Dockerfile .
# The digest is a placeholder until library-agents v0.1.0 publishes sandbox-base.
FROM docker.io/metacensus/sandbox-base:v0.1.0@sha256:0000000000000000000000000000000000000000000000000000000000000000
USER root
# The engine: COPY leaves it owned by root, so the sandbox user cannot write it.
COPY comparanda/scripts /opt/comparanda/scripts
COPY comparanda/docs /opt/comparanda/docs
# Alpine's python3 is 3.14; uv's CPython 3.12 comes first on PATH as python3.
ENV UV_PYTHON_INSTALL_DIR=/opt/python
RUN apk add --no-cache uv poppler-utils \
 && uv python install 3.12 \
 && ln -s "$(uv python find 3.12)" /usr/local/bin/python3 \
 && echo 'PyYAML==6.0.3 --hash=sha256:41715c910c881bc081f1e8872880d3c650acf13dfa8214bad49ed4cede7c34ea --hash=sha256:8dc52c23056b9ddd46818a57b78404882310fb473d63f17b07d5c40421e47f8e' > /tmp/wheels.txt \
 && uvx --no-cache --python 3.12 --from pip==26.3 pip download --only-binary=:all: --require-hashes -r /tmp/wheels.txt --dest /opt/wheels \
 && rm /tmp/wheels.txt
# Offline, every uv run resolves from the wheels above.
ENV UV_OFFLINE=1 UV_FIND_LINKS=/opt/wheels UV_PYTHON_DOWNLOADS=never
USER sandbox
