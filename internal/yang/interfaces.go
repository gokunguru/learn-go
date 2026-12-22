package yang

import (
	"encoding/xml"
	"fmt"
	"strings"
)

// RPCReply maps the NETCONF <rpc-reply> payload for ietf-interfaces.
type RPCReply struct {
	RPCError   *RPCError   `xml:"rpc-error"`
	Interfaces []Interface `xml:"data>interfaces>interface"`
}

// RPCError maps a NETCONF <rpc-error> element returned on failed operations.
type RPCError struct {
	Type    string `xml:"error-type"`
	Tag     string `xml:"error-tag"`
	Message string `xml:"error-message"`
}

// Interface represents a single YANG interface entry.
type Interface struct {
	Name        string     `xml:"name"`
	Description string     `xml:"description"`
	Enabled     bool       `xml:"enabled"`
	IPv4        []IPv4Addr `xml:"ipv4>address"`
}

// IPv4Addr holds an interface IPv4 address and netmask.
type IPv4Addr struct {
	IP      string `xml:"ip"`
	Netmask string `xml:"netmask"`
}

// IPv4Display formats assigned IPv4 addresses or "unassigned" when absent.
func (i Interface) IPv4Display() string {
	if len(i.IPv4) == 0 {
		return "unassigned"
	}
	parts := make([]string, 0, len(i.IPv4))
	for _, addr := range i.IPv4 {
		parts = append(parts, fmt.Sprintf("%s (%s)", addr.IP, addr.Netmask))
	}
	return strings.Join(parts, ", ")
}

// FormatLine formats an interface summary line including optional description.
func (i Interface) FormatLine() string {
	line := fmt.Sprintf("%-20s enabled=%-5v ip=%s", i.Name, i.Enabled, i.IPv4Display())
	if desc := strings.TrimSpace(i.Description); desc != "" {
		line += fmt.Sprintf(" desc=%q", desc)
	}
	return line
}

// ParseInterfaces decodes an ietf-interfaces NETCONF <rpc-reply> XML payload.
func ParseInterfaces(rawXML string) ([]Interface, error) {
	if strings.TrimSpace(rawXML) == "" {
		return nil, fmt.Errorf("empty XML payload")
	}
	var reply RPCReply
	if err := xml.Unmarshal([]byte(rawXML), &reply); err != nil {
		return nil, fmt.Errorf("decode ietf-interfaces XML: %w", err)
	}
	if reply.RPCError != nil {
		return nil, fmt.Errorf("netconf rpc-error (%s/%s): %s",
			strings.TrimSpace(reply.RPCError.Type),
			strings.TrimSpace(reply.RPCError.Tag),
			strings.TrimSpace(reply.RPCError.Message),
		)
	}
	return reply.Interfaces, nil
}
