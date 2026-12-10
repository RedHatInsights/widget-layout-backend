# Build stage
FROM registry.access.redhat.com/hi/nodejs:22-builder@sha256:cc41a3911abf733582755bee0b7052d0f8f96918fccbb2815061b9962fedf1b4 AS builder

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
FROM registry.access.redhat.com/hi/nodejs:22@sha256:0e705a1606e48eb331d40d98b4b2604d04015b75e3acf94e995be0ab5d011eaf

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
