.PHONY: all clean

all:
	for dir in day-*/part-*/; do \
		make -C "$${dir}"; \
	done

clean:
	for dir in day-*/part-*/; do \
		make -C "$${dir}" clean; \
	done
