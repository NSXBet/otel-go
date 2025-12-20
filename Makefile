.PHONY: all setup create_keys build run clean docker-up test lint

include tooling/makefiles/Makefile.defs
include tooling/makefiles/Makefile.build
include tooling/makefiles/Makefile.format
include tooling/makefiles/Makefile.gen
include tooling/makefiles/Makefile.testing
include tooling/makefiles/Makefile.lint
include tooling/makefiles/Makefile.release

# Default target
all: setup
