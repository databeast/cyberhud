package panels

import "strings"

// docPageGroups names the shared documentation page of panels that are the
// same board wired differently (SPI and I2C variants) or documented
// together.
var docPageGroups = map[string]string{
	"waveshare-2.23-oled-hat-spi": "waveshare-2-23-oled-hat",
	"waveshare-2.23-oled-hat-i2c": "waveshare-2-23-oled-hat",
	"waveshare-1.44":              "waveshare-1-44-lcd-hat",
}

// DocPage is the name of the panel's page in the documentation's
// getting-started section, without the ".md": the panel's name with dots and
// spaces as hyphens, or its group's page.
func (d Definition) DocPage() string {
	if page, ok := docPageGroups[d.Name]; ok {
		return page
	}
	return strings.NewReplacer(".", "-", " ", "-").Replace(d.Name)
}
