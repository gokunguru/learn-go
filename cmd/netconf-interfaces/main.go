package main

import (
	"fmt"
	"log"

	"github.com/scrapli/scrapligo/driver/netconf"
	"github.com/scrapli/scrapligo/driver/options"

	"github.com/gokunguru/learn-go/internal/config"
	"github.com/gokunguru/learn-go/internal/yang"
)

func main() {
	cfg := config.LoadDevice("DEVNET_NETCONF_PORT")

	d, err := netconf.NewDriver(
		cfg.Host,
		options.WithPort(cfg.Port),
		options.WithAuthUsername(cfg.User),
		options.WithAuthPassword(cfg.Pass),
		options.WithAuthNoStrictKey(),
	)
	if err != nil {
		log.Fatal(err)
	}
	if err := d.Open(); err != nil {
		log.Fatal(err)
	}
	defer d.Close()

	filter := `<interfaces xmlns="urn:ietf:params:xml:ns:yang:ietf-interfaces"></interfaces>`
	resp, err := d.Get(filter)
	if err != nil {
		log.Fatal(err)
	}
	if resp.Failed != nil {
		log.Fatal(resp.Failed)
	}

	interfaces, err := yang.ParseInterfaces(resp.Result)
	if err != nil {
		log.Fatal(err)
	}

	for _, iface := range interfaces {
		fmt.Printf("%-20s enabled=%-5v ip=%s\n", iface.Name, iface.Enabled, iface.IPv4Display())
	}
}
