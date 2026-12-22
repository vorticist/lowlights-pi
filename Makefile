.PHONY: build install start stop run

-include local.mk

PI ?= $(error set PI = user@host in local.mk)

build:
	docker build -t lowlights-builder -f Dockerfile.build .
	docker run --rm --network host -v $(CURDIR):/src lowlights-builder go build -p 4 -o bin/lowlights ./cmd/app

install: build
	scp bin/lowlights lowlights.service $(PI):
	ssh $(PI) 'sudo install -m 755 lowlights /usr/local/bin/ && \
		install -D -m 644 lowlights.service ~/.config/systemd/user/lowlights.service && \
		rm lowlights lowlights.service && \
		sudo loginctl enable-linger $$USER && \
		systemctl --user daemon-reload && \
		systemctl --user enable lowlights && \
		systemctl --user restart lowlights'

start stop:
	ssh $(PI) 'systemctl --user $@ lowlights'

run:
	go run ./cmd/app
