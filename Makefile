GO ?= go
PKG_CONFIG_WRAPPER := $(CURDIR)/.pc-bin/pkg-config-wrapper
EMBED_DIR := internal/embed
DATA_SRC := data
GOHOWDY_BIN_PATH ?= /usr/bin
GOHOWDY_LIB_PATH ?= /usr/lib/gohowdy
# Arch Linux 使用 /usr/lib/security, 其他发行版使用 /lib/security
PAM_MODULE_PATH ?= $(shell [ -d /usr/lib/security ] && echo /usr/lib/security || echo /lib/security)

export CGO_ENABLED=1
export PKG_CONFIG=$(PKG_CONFIG_WRAPPER)

all: data gohowdy gohowdy-auth pam_gohowdy.so

data:
	@mkdir -p $(EMBED_DIR)/pigo $(EMBED_DIR)/models
	@if [ -f $(DATA_SRC)/pigo/facefinder ]; then \
		cp -f $(DATA_SRC)/pigo/facefinder $(EMBED_DIR)/pigo/facefinder; \
		chmod 644 $(EMBED_DIR)/pigo/facefinder; \
	fi
	@if [ -f $(DATA_SRC)/models/nn4.small2.v1.t7 ]; then \
		cp -f $(DATA_SRC)/models/nn4.small2.v1.t7 $(EMBED_DIR)/models/nn4.small2.v1.t7; \
		chmod 644 $(EMBED_DIR)/models/nn4.small2.v1.t7; \
	fi
	@if [ ! -f $(EMBED_DIR)/models/nn4.small2.v1.t7 ]; then \
		echo "WARNING: OpenFace model not found at $(DATA_SRC)/models/nn4.small2.v1.t7"; \
		echo "Run: make download-model"; \
		touch $(EMBED_DIR)/models/nn4.small2.v1.t7; \
	fi

download-model:
	mkdir -p $(DATA_SRC)/models
	wget -O $(DATA_SRC)/models/nn4.small2.v1.t7 \
		"https://storage.cmusatyalab.org/openface-models/nn4.small2.v1.t7"
	cp $(DATA_SRC)/models/nn4.small2.v1.t7 $(EMBED_DIR)/models/nn4.small2.v1.t7

gohowdy: data
	$(GO) build -ldflags="-s -w" -o $(CURDIR)/build/gohowdy github.com/jalright/gohowdy/cmd/gohowdy

gohowdy-auth: data
	$(GO) build -ldflags="-s -w" -o $(CURDIR)/build/gohowdy-auth github.com/jalright/gohowdy/cmd/gohowdy-auth

pam_gohowdy.so: data
	$(GO) build -buildmode=c-shared -ldflags="-s -w" -o $(CURDIR)/build/pam_gohowdy.so github.com/jalright/gohowdy/cmd/pam-gohowdy

install-bin: build/gohowdy build/gohowdy-auth
	install -d $(DESTDIR)$(GOHOWDY_BIN_PATH)
	install -m 755 build/gohowdy $(DESTDIR)$(GOHOWDY_BIN_PATH)/gohowdy
	install -d $(DESTDIR)$(GOHOWDY_LIB_PATH)
	install -m 755 build/gohowdy-auth $(DESTDIR)$(GOHOWDY_LIB_PATH)/gohowdy-auth

install-pam: build/pam_gohowdy.so
	install -d $(DESTDIR)$(PAM_MODULE_PATH)
	install -m 644 build/pam_gohowdy.so $(DESTDIR)$(PAM_MODULE_PATH)/pam_gohowdy.so

install: install-bin install-pam install-model install-dirs
	@if [ ! -f /etc/gohowdy/config.ini ]; then \
		mkdir -p /etc/gohowdy; \
		echo "[core]" > /etc/gohowdy/config.ini; \
		echo "detection-notice = false" >> /etc/gohowdy/config.ini; \
		echo "no-confirmation = false" >> /etc/gohowdy/config.ini; \
		echo "abort-if-ssh = true" >> /etc/gohowdy/config.ini; \
		echo "abort-if-lid-closed = true" >> /etc/gohowdy/config.ini; \
		echo "" >> /etc/gohowdy/config.ini; \
		echo "[video]" >> /etc/gohowdy/config.ini; \
		echo "device-path = /dev/video0" >> /etc/gohowdy/config.ini; \
		echo "certainty = 6.0" >> /etc/gohowdy/config.ini; \
		echo "timeout = 4" >> /etc/gohowdy/config.ini; \
		echo "dark-threshold = 60" >> /etc/gohowdy/config.ini; \
		echo "max-height = 320" >> /etc/gohowdy/config.ini; \
		echo "rotate = 0" >> /etc/gohowdy/config.ini; \
		echo "[+] Created /etc/gohowdy/config.ini"; \
	fi

install-model:
	@if [ -f $(DATA_SRC)/models/nn4.small2.v1.t7 ]; then \
		mkdir -p $(DESTDIR)/usr/share/gohowdy; \
		install -m 644 $(DATA_SRC)/models/nn4.small2.v1.t7 $(DESTDIR)/usr/share/gohowdy/nn4.small2.v1.t7; \
		echo "[+] Installed model to /usr/share/gohowdy/"; \
	fi

install-dirs:
	mkdir -p /etc/gohowdy/models
	mkdir -p /var/log/gohowdy

uninstall:
	rm -f $(DESTDIR)$(GOHOWDY_BIN_PATH)/gohowdy
	rm -f $(DESTDIR)$(GOHOWDY_LIB_PATH)/gohowdy-auth
	rm -f $(DESTDIR)$(PAM_MODULE_PATH)/pam_gohowdy.so
	@echo "Removed gohowdy, gohowdy-auth, and pam_gohowdy.so"
	@echo ""
	@echo "Manually remove (contains user data):"
	@echo "  rm -rf /etc/gohowdy"
	@echo "  rm -rf /var/log/gohowdy"

clean:
	rm -rf build/
	rm -f $(EMBED_DIR)/pigo/facefinder $(EMBED_DIR)/models/nn4.small2.v1.t7

.PHONY: all gohowdy gohowdy-auth pam_gohowdy.so install install-pam install-bin install-dirs uninstall clean data download-model
