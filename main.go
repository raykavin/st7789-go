package main

import (
	"image/color"
	"machine"

	"tinygo.org/x/drivers/st7789"
)

func main() {
	// configure the display
	machine.SPI0.Configure(machine.SPIConfig{
		Frequency: 62_500_000, // 62.5MHz
		Mode:      3,
		SCK:       machine.SPI0_SCK_PIN,
		SDI:       machine.SPI0_SDI_PIN,
		SDO:       machine.SPI0_SDO_PIN,
	})

	display := st7789.New(machine.SPI0,
		machine.TFT_RST,       // reset
		machine.TFT_WRX,       // data/command
		machine.TFT_CS,        // chip select
		machine.TFT_BACKLIGHT) // backlight

	display.Configure(st7789.Config{
		Rotation: st7789.ROTATION_270,
		Height:   320,
	})

	width, height := display.Size()

	white := color.RGBA{255, 255, 255, 255}
	red := color.RGBA{255, 0, 0, 255}
	blue := color.RGBA{0, 0, 255, 255}
	green := color.RGBA{0, 255, 0, 255}
	black := color.RGBA{0, 0, 0, 255}

	display.FillRectangle(0, 0, width/2, height/2, white)
	display.FillRectangle(width/2, 0, width/2, height/2, red)
	display.FillRectangle(0, height/2, width/2, height/2, green)
	display.FillRectangle(width/2, height/2, width/2, height/2, blue)
	display.FillRectangle(width/4, height/4, width/2, height/2, black)
}
