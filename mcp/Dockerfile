# Build stage
FROM registry.access.redhat.com/hi/nodejs:22-builder@sha256:fdc8cb3f5e7eb8c7ebab1f24c0aac623c2db87f049084c31474d9d2f3cf79e27 AS builder

USER 0

WORKDIR /app

# Copy package files
COPY package.json package-lock.json ./

# Copy source code
COPY tsconfig.json ./
COPY src ./src

# Install all dependencies, build, then prune to production only
RUN npm ci && \
    npm run build && \
    npm prune --production && \
    npm cache clean --force

# Production stage
FROM registry.access.redhat.com/hi/nodejs:22@sha256:44f7681f6663049af56bdad3de431164c6ef0ce0c3cdee392fda1da78072b733

WORKDIR /app

# Copy package.json for dependency metadata
COPY --chown=1001:0 package.json ./

# Copy production dependencies from builder
COPY --from=builder --chown=1001:0 /app/node_modules ./node_modules

# Copy built application
COPY --from=builder --chown=1001:0 /app/dist ./dist

# Switch to non-root user
USER 1001

# Expose port
EXPOSE 8001

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD ["node", "-e", "require('http').get('http://127.0.0.1:8001/healthz', (res) => { res.resume(); process.exit(res.statusCode === 200 ? 0 : 1); }).on('error', () => process.exit(1));"]

# Start the application
CMD ["node", "dist/index.js"]
