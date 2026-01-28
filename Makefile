# =============================================================================
# MandaCode IDP - Makefile
# =============================================================================

-include .make.env

# Migration directory
MIGRATIONS_DIR := ent/migrate/migrations

# Ent schema path
SCHEMA_PATH := ent/schema

# Dev database URL for Atlas
DEV_URL := docker://postgres/17

# Ent directory (where generate.go is located)
ENT_DIR := ent

# =============================================================================
# Ent Code Generation Commands
# =============================================================================

.PHONY: generate-ent
generate-ent:
	@echo "🔧 Generating ent code..."
	@cd $(ENT_DIR) && go generate .
	@echo "✅ Ent code generated successfully!"

# =============================================================================
# Migration Commands
# =============================================================================

.PHONY: migrate
migrate:
ifndef MIGRATE_NAME
	$(error MIGRATE_NAME is required. Usage: make migrate MIGRATE_NAME=your_migration_name)
endif
	@echo "📦 Generating migration: $(MIGRATE_NAME)"
	@atlas migrate diff $(MIGRATE_NAME) \
		--dev-url "$(DEV_URL)" \
		--dir "file://$(MIGRATIONS_DIR)" \
		--to "ent://$(SCHEMA_PATH)"
	@echo "✅ Migration generated: $(MIGRATIONS_DIR)/$(MIGRATE_NAME).sql"

# =============================================================================
# Docker Build Commands
# =============================================================================

.PHONY: docker-build
docker-build: docker-build-auth docker-build-mgmt docker-build-mig
	@echo "✅ All Docker images built successfully!"

.PHONY: docker-build-auth
docker-build-auth:
	@echo "🐳 Building auth Docker image..."
	@docker build -f build/auth.Dockerfile -t $(AUTH_IMAGE):$(TAG) .
	@echo "✅ Auth image built: $(AUTH_IMAGE):$(TAG)"

.PHONY: docker-build-mgmt
docker-build-mgmt:
	@echo "🐳 Building mgmt Docker image..."
	@docker build -f build/mgmt.Dockerfile -t $(MGMT_IMAGE):$(TAG) .
	@echo "✅ Mgmt image built: $(MGMT_IMAGE):$(TAG)"

.PHONY: docker-build-mig
docker-build-mig:
	@echo "🐳 Building migration Docker image..."
	@docker build -f build/mig.Dockerfile -t $(MIG_IMAGE):$(TAG) .
	@echo "✅ Migration image built: $(MIG_IMAGE):$(TAG)"

# =============================================================================
# Docker Buildx (Multi-platform) Commands
# =============================================================================

.PHONY: docker-buildx
docker-buildx: docker-buildx-auth docker-buildx-mgmt docker-buildx-mig
	@echo "✅ All multi-platform Docker images built successfully!"

.PHONY: docker-buildx-auth
docker-buildx-auth:
	@echo "🐳 Building multi-platform auth Docker image..."
	@docker buildx build \
		--platform linux/amd64,linux/arm64 \
		-f build/auth.Dockerfile \
		-t $(AUTH_IMAGE):$(TAG) \
		--push .
	@echo "✅ Auth multi-platform image built: $(AUTH_IMAGE):$(TAG)"

.PHONY: docker-buildx-mgmt
docker-buildx-mgmt:
	@echo "🐳 Building multi-platform mgmt Docker image..."
	@docker buildx build \
		--platform linux/amd64,linux/arm64 \
		-f build/mgmt.Dockerfile \
		-t $(MGMT_IMAGE):$(TAG) \
		--push .
	@echo "✅ Mgmt multi-platform image built: $(MGMT_IMAGE):$(TAG)"

.PHONY: docker-buildx-mig
docker-buildx-mig:
	@echo "🐳 Building multi-platform migration Docker image..."
	@docker buildx build \
		--platform linux/amd64,linux/arm64 \
		-f build/mig.Dockerfile \
		-t $(MIG_IMAGE):$(TAG) \
		--push .
	@echo "✅ Migration multi-platform image built: $(MIG_IMAGE):$(TAG)"

# =============================================================================
# Help
# =============================================================================

.PHONY: help
help:
	@echo "MandaCode IDP - Makefile Commands"
	@echo ""
	@echo "Ent Code Generation Commands:"
	@echo "  make generate-ent                       - Generate ent code"
	@echo ""
	@echo "Migration Commands:"
	@echo "  make migrate MIGRATE_NAME=name          - Generate migration"
	@echo ""
	@echo "Docker Build Commands:"
	@echo "  make docker-build                       - Build all Docker images"
	@echo "  make docker-build-auth                  - Build auth Docker image"
	@echo "  make docker-build-mgmt                  - Build mgmt Docker image"
	@echo "  make docker-build-mig                   - Build migration Docker image"
	@echo ""
	@echo "Docker Buildx (Multi-platform) Commands:"
	@echo "  make docker-buildx                      - Build all multi-platform Docker images"
	@echo "  make docker-buildx-auth                 - Build multi-platform auth image"
	@echo "  make docker-buildx-mgmt                 - Build multi-platform mgmt image"
	@echo "  make docker-buildx-mig                  - Build multi-platform migration image"
	@echo ""
	@echo "Examples:"
	@echo "  make generate-ent"
	@echo "  make migrate MIGRATE_NAME=add_user_column"
	@echo "  make docker-build-auth"
	@echo ""
	@echo "Using .make.env file:"
	@echo "  Create .make.env with your configuration"
	@echo "  Example:"
	@echo "    TAG=latest"
	@echo "    AUTH_IMAGE=registry.example.com/mc-idp/auth"
	@echo "    MGMT_IMAGE=registry.example.com/mc-idp/mgmt"
	@echo "    MIG_IMAGE=registry.example.com/mc-idp/migration"
	@echo ""
