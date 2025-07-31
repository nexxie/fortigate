FROM alpine:3.19

# Add non-root user
RUN adduser -D -u 1000 fortigate

# Install tools for debugging and shell access
RUN apk add --no-cache \
    bash \
    curl \
    jq \
    tzdata \
    busybox-extras \
    vim \
    htop \
    tcpdump \
    bind-tools

# Create directories and copy files
RUN mkdir -p /config /bin
COPY fortigate_exporter /bin/fortigate_exporter
COPY test-auth.yaml /config/fortigate-key.yaml

# Set permissions
RUN chown -R fortigate:fortigate /config /bin/fortigate_exporter && \
    chmod +x /bin/fortigate_exporter

# Create debug entrypoint script
RUN printf '#!/bin/ash\n\
echo "=== Debug Info ==="\n\
echo "Current user: $(/usr/bin/whoami)"\n\
echo ""\n\
echo "Files check:"\n\
/bin/ls -la /bin/entrypoint.sh /bin/fortigate_exporter /config/fortigate-key.yaml\n\
echo ""\n\
echo "Config file contents:"\n\
echo "-------------------"\n\
/bin/cat /config/fortigate-key.yaml\n\
echo "-------------------"\n\
echo ""\n\
echo "All Environment variables:"\n\
echo "-------------------"\n\
/usr/bin/env | /bin/grep "token"\n\
echo "-------------------"\n\
echo ""\n\
echo "=== End Debug ==="\n\
echo ""\n\
if [ -x /bin/bash ]; then\n\
  exec /bin/bash -c "/bin/fortigate_exporter -auth-file /config/fortigate-key.yaml"\n\
else\n\
  exec /bin/ash -c "/bin/fortigate_exporter -auth-file /config/fortigate-key.yaml"\n\
fi' > /bin/entrypoint.sh && \
    chmod +x /bin/entrypoint.sh && \
    chown fortigate:fortigate /bin/entrypoint.sh

USER fortigate

EXPOSE 9710

ENTRYPOINT ["/bin/ash", "/bin/entrypoint.sh"]
