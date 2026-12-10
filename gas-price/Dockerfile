FROM --platform=$BUILDPLATFORM ghcr.io/astral-sh/uv:0.13.13 AS uv

FROM --platform=$BUILDPLATFORM python:3.13-slim-bookworm AS dependencies
ARG TARGETARCH
WORKDIR /app
COPY --from=uv /uv /usr/local/bin/uv
COPY requirements.txt .
RUN case "$TARGETARCH" in \
        amd64) python_platform=x86_64-unknown-linux-gnu ;; \
        arm64) python_platform=aarch64-unknown-linux-gnu ;; \
        *) echo "Unsupported architecture: $TARGETARCH" >&2; exit 1 ;; \
    esac && \
    uv pip install --no-cache --only-binary :all: \
        --python /usr/local/bin/python --python-platform "$python_platform" \
        --target /opt/gas-price-deps --requirements requirements.txt

FROM python:3.13-slim-bookworm
ENV PYTHONPATH=/opt/gas-price-deps \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    TZ=America/Toronto
WORKDIR /app
COPY --from=dependencies /opt/gas-price-deps /opt/gas-price-deps
COPY main.py .
USER 65534:65534
RUN python -c 'from main import CURL_AVAILABLE; assert CURL_AVAILABLE'
ENTRYPOINT ["python", "main.py"]
