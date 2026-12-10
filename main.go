package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/scrapli/scrapligo/driver/options"
	"github.com/scrapli/scrapligo/platform"
)

func mustEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("variable manquante : %s", key)
	}
	return val
}

func main() {
	host := mustEnv("DEVNET_HOST")
	user := mustEnv("DEVNET_USER")
	pass := mustEnv("DEVNET_PASS")
	port, err := strconv.Atoi(mustEnv("DEVNET_SSH_PORT"))
	if err != nil {
		log.Fatalf("port invalide : %v", err)
	}

	p, err := platform.NewPlatform(
		"cisco_iosxe",
		host,
		options.WithPort(port),
		options.WithAuthUsername(user),
		options.WithAuthPassword(pass),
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
