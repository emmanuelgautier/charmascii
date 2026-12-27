FROM scratch
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/charmascii /charmascii
ENTRYPOINT ["/charmascii"]
