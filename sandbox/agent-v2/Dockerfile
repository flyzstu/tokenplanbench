# Preparation uses an already-local, pinned upstream image; never a floating tag.
FROM node:24.22.3-bookworm-slim@sha256:dc26ae92c9fb15cf6b1d63e20f0944b2efe0f115b20e00be48fb23fceb061c54
USER root
RUN mkdir -p /work /home/bench && chown -R 10001:10001 /work /home/bench
USER 10001:10001
ENV HOME=/home/bench
WORKDIR /work
CMD ["sleep", "infinity"]
