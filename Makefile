# emobox — Web UI (zashboard fork, ui/) + Go backend (backend/)
#
#   make ui            构建 Web UI（pnpm）并把 dist/ 拷进 backend 内嵌目录
#   make backend       vet + test + 构建含内嵌 UI 的 emobox 二进制
#   make all           ui + backend
#   make install-backend  安装到 /usr/local/bin/emobox（需 root）

VERSION ?= $(shell git describe --tags 2>/dev/null || date +%Y%m%d)
EMBED_DIR := backend/internal/httpapi/embed_ui/ui

.PHONY: ui backend all install-backend clean

ui:
	cd ui && pnpm install --frozen-lockfile
	cd ui && pnpm build
	rm -rf $(EMBED_DIR)
	mkdir -p $(EMBED_DIR)
	cp -a ui/dist/. $(EMBED_DIR)/
	@echo "已把 ui/dist 拷入 $(EMBED_DIR)（placeholder index.html 保留在包内）"

backend:
	cd backend && go vet ./...
	cd backend && go test ./...
	cd backend && go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" \
		-o emobox ./cmd/emobox

all: ui backend

install-backend: backend
	install -Dm755 backend/emobox /usr/local/bin/emobox
	@echo "已安装 /usr/local/bin/emobox；记得执行 systemctl daemon-reload 并重启 emobox 服务"

clean:
	rm -rf ui/dist $(EMBED_DIR)
	# 恢复占位页：embed 指令要求目标非空
	mkdir -p $(EMBED_DIR)
	git checkout -- $(EMBED_DIR)/index.html 2>/dev/null || true
