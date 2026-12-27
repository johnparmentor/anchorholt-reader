# SPDX-License-Identifier: Apache-2.0
FROM scratch
COPY reader /app
USER 65532:65532
ENTRYPOINT ["/app"]
