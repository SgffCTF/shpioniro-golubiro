#!/bin/sh


qemu-system-x86_64 \
	-kernel ./bzImage2 \
	-nographic \
	-append "earlyprintk=serial,ttyS0 console=ttyS0 init=/init quiet loglevel=3" \
	-initrd ./initramfs.cpio.gz \
	-netdev user,id=net0,hostfwd=tcp::2222-:22 \
    -device e1000,netdev=net0 \
	-smp 1 \
    -m 128M \
    -cpu qemu64,+smep,+smap