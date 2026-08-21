# Base Image Digest Management

## Current Pinned Images

### Build Stage
- **Image**: `golang:1.25-alpine`
- **Digest**: `sha256:1ae0735f00daffa3aaf1363a5184c0d2dc55c78e3db4ec70241cdac97bf84b59`
- **Last Updated**: 2026-08-21
- **Reason**: Reproducible builds, prevent unexpected Go version changes

### Runtime Stage
- **Image**: `alpine:3.23`
- **Digest**: `sha256:fd791d74b68913cbb027c6546007b3f0d3bc45125f797758156952bc2d6daf40`
- **Last Updated**: 2026-08-21
- **Reason**: Security, reproducibility, prevent package repository changes

## Why Digest Pinning?

1. **Reproducibility**: Same Dockerfile always produces identical builds
2. **Security**: Explicit control over when base images update
3. **Stability**: Prevents unexpected breaking changes from upstream
4. **Audit Trail**: Clear record of what base images were used

## How to Update Digests

### Manual Update
```bash
# Get latest digest for golang:1.22-alpine
docker pull golang:1.22-alpine
docker inspect golang:1.22-alpine | grep -A 1 RepoDigests

# Get latest digest for alpine:3.19.1
docker pull alpine:3.19.1
docker inspect alpine:3.19.1 | grep -A 1 RepoDigests
```

## Update Policy

- **Security patches**: Update within 48 hours of CVE disclosure
- **Minor updates**: Review and update monthly
- **Major updates**: Test thoroughly in staging before production
