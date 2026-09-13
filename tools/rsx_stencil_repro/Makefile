PS3DEV ?= /usr/local/ps3dev
export PSL1GHT ?= $(PS3DEV)
CC := $(PS3DEV)/ppu/bin/powerpc64-ps3-elf-gcc
CGCOMP := $(PS3DEV)/bin/cgcomp
CFLAGS := -std=gnu99 -O2 -Wall -Wextra -mcpu=cell -I$(PS3DEV)/ppu/include -Ibuild
LIBS := -L$(PS3DEV)/ppu/lib -lrsx -lgcm_sys -lrt -llv2
all: build/rsx_stencil_repro.elf
build:
	mkdir -p build
build/pass.vpo: shaders/pass.vcg | build
	$(CGCOMP) -v $< $@
build/sample.fpo: shaders/sample.fcg | build
	$(CGCOMP) -f $< $@
build/kill.fpo: shaders/kill.fcg | build
	$(CGCOMP) -f $< $@
build/shaders.h: build/pass.vpo build/sample.fpo build/kill.fpo
	python3 -c 'from pathlib import Path; print("\n".join("static const unsigned char "+n+"[] __attribute__((aligned(16))) = {"+",".join(map(str,Path("build/"+f).read_bytes()))+"};" for n,f in [("vertex_program","pass.vpo"),("fragment_program","sample.fpo"),("kill_program","kill.fpo")]))' > $@
build/rsx_stencil_repro.elf: main.c build/shaders.h
	$(CC) $(CFLAGS) $< $(LIBS) -o $@
	$(PS3DEV)/bin/sprxlinker $@
build/rsx_stencil_repro.self: build/rsx_stencil_repro.elf
	$(PS3DEV)/ppu/bin/powerpc64-ps3-elf-strip $< -o build/rsx_stencil_repro.stripped.elf
	$(PS3DEV)/bin/sprxlinker build/rsx_stencil_repro.stripped.elf
	$(PS3DEV)/bin/make_self build/rsx_stencil_repro.stripped.elf $@
