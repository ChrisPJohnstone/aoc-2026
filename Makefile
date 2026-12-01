CONTAINER_ENGINE ?= podman

.PHONY: all clean lint

all:
	for dir in day-*/part-*/; do \
		make -C "$${dir}"; \
	done

clean:
	for dir in day-*/part-*/; do \
		make -C "$${dir}" clean; \
	done

lint:
	for dir in day-*/part-*/; do \
		make -C "$${dir}" lint CONTAINER_ENGINE=$(CONTAINER_ENGINE); \
	done
