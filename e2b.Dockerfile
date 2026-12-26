FROM us-central1-docker.pkg.dev/amp-prod-0/amp-orb/amp-orb@sha256:1ae68572137e828dd0faf277fdfde8c3ea8c1ce83daddaf90bba1e112f19a778

# Protect both parent directories so the executable cannot be replaced by rename.
USER root
RUN test ! -L /usr/local && test ! -L /usr/local/bin && test ! -L /usr/local/bin/node && \
    chown root:root /usr/local /usr/local/bin /usr/local/bin/node && \
    chmod 0755 /usr/local /usr/local/bin /usr/local/bin/node

USER user
RUN test "$(command -v node)" = /usr/local/bin/node && \
    test "$(node --version)" = v26.15.1 && \
    test ! -w /usr/local && test ! -w /usr/local/bin && test ! -w /usr/local/bin/node
