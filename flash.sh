rm firmware.bin
tinygo build -target=m5stack -o firmware.bin main.go 
esptool --chip esp32 --port COM5 write_flash -z 0x1000 firmware.bin