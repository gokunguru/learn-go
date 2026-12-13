package yang

import (
	"encoding/xml"
	"fmt"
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

// IPv4Display formats the primary IPv4 address or "unassigned" when absent.
func (i Interface) IPv4Display() string {
	if len(i.IPv4) == 0 {
		return "unassigned"
	}
	return fmt.Sprintf("%s (%s)", i.IPv4[0].IP, i.IPv4[0].Netmask)
}

// ParseInterfaces decodes an ietf-interfaces NETCONF <rpc-reply> XML payload.
func ParseInterfaces(rawXML string) ([]Interface, error) {
	if rawXML == "" {
		return nil, fmt.Errorf("empty XML payload")
	}
	var reply RPCReply
	if err := xml.Unmarshal([]byte(rawXML), &reply); err != nil {
		return nil, fmt.Errorf("decode ietf-interfaces XML: %w", err)
	}
	return reply.Interfaces, nil
}
