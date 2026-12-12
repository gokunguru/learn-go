package main

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/scrapli/scrapligo/driver/netconf"
	"github.com/scrapli/scrapligo/driver/options"

	"github.com/gokunguru/learn-go/internal/config"
)

// RPCReply maps the NETCONF <rpc-reply> payload for ietf-interfaces.
type RPCReply struct {
	Interfaces []Interface `xml:"data>interfaces>interface"`
}

// Interface represents a single YANG interface entry.
type Interface struct {
	Name    string     `xml:"name"`
	Enabled bool       `xml:"enabled"`
	IPv4    []IPv4Addr `xml:"ipv4>address"`
}

// IPv4Addr holds an interface IPv4 address and netmask.
type IPv4Addr struct {
	IP      string `xml:"ip"`
	Netmask string `xml:"netmask"`
}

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

	var reply RPCReply
	if err := xml.Unmarshal([]byte(resp.Result), &reply); err != nil {
		log.Fatal(err)
	}

	for _, iface := range reply.Interfaces {
		ip := "unassigned"
		if len(iface.IPv4) > 0 {
			ip = iface.IPv4[0].IP + " (" + iface.IPv4[0].Netmask + ")"
		}
		fmt.Printf("%-20s enabled=%-5v ip=%s\n", iface.Name, iface.Enabled, ip)
	}
}
