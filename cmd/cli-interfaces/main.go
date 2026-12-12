package main

import (
	"fmt"
	"log"

	"github.com/scrapli/scrapligo/driver/options"
	"github.com/scrapli/scrapligo/platform"

	"github.com/gokunguru/learn-go/internal/config"
)

func main() {
	cfg := config.LoadDevice("DEVNET_SSH_PORT")

	p, err := platform.NewPlatform(
		"cisco_iosxe",
		cfg.Host,
		options.WithPort(cfg.Port),
		options.WithAuthUsername(cfg.User),
		options.WithAuthPassword(cfg.Pass),
		options.WithAuthNoStrictKey(),
	)
	if err != nil {
		log.Fatal(err)
	}

	d, err := p.GetNetworkDriver()
	if err != nil {
		log.Fatal(err)
	}
	if err := d.Open(); err != nil {
		log.Fatal(err)
	}
	defer d.Close()

	resp, err := d.SendCommand("show ip interface brief")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.Result)
}
