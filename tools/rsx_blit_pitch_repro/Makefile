PS3DEV ?= /usr/local/ps3dev
export PSL1GHT ?= $(PS3DEV)
CC := $(PS3DEV)/ppu/bin/powerpc64-ps3-elf-gcc
CFLAGS := -std=gnu99 -O2 -Wall -Wextra -mcpu=cell -I$(PS3DEV)/ppu/include
LIBS := -L$(PS3DEV)/ppu/lib -lrsx -lgcm_sys -lrt -llv2
all: build/rsx_blit_pitch_repro.elf
build:
	mkdir -p build
build/rsx_blit_pitch_repro.elf: main.c | build
	$(CC) $(CFLAGS) $< $(LIBS) -o $@
	$(PS3DEV)/bin/sprxlinker $@
