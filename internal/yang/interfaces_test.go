package yang

import "testing"

func TestParseInterfaces(t *testing.T) {
	sampleReply := `<rpc-reply xmlns="urn:ietf:params:xml:ns:netconf:base:1.0" message-id="101">
		<data>
			<interfaces xmlns="urn:ietf:params:xml:ns:yang:ietf-interfaces">
				<interface>
					<name>GigabitEthernet1</name>
					<description>Uplink</description>
					<enabled>true</enabled>
					<ipv4 xmlns="urn:ietf:params:xml:ns:yang:ietf-ip">
						<address><ip>10.10.20.148</ip><netmask>255.255.255.0</netmask></address>
						<address><ip>10.10.20.149</ip><netmask>255.255.255.0</netmask></address>
					</ipv4>
				</interface>
				<interface>
					<name>GigabitEthernet2</name>
					<enabled>false</enabled>
				</interface>
			</interfaces>
		</data>
	</rpc-reply>`

	rpcErrReply := `<rpc-reply xmlns="urn:ietf:params:xml:ns:netconf:base:1.0" message-id="102">
		<rpc-error>
			<error-type>protocol</error-type>
			<error-tag>access-denied</error-tag>
			<error-message>authorization failed</error-message>
		</rpc-error>
	</rpc-reply>`

	tests := []struct {
		name        string
		rawXML      string
		wantCount   int
		wantFirstIP string
		wantDesc    string
		wantErr     bool
	}{
		{
			name:        "valid catalyst 8000v reply",
			rawXML:      sampleReply,
			wantCount:   2,
			wantFirstIP: "10.10.20.148 (255.255.255.0), 10.10.20.149 (255.255.255.0)",
			wantDesc:    "Uplink",
		},
		{
			name:    "empty payload returns error",
			rawXML:  "",
			wantErr: true,
		},
		{
			name:    "whitespace payload returns error",
			rawXML:  "   \n\t  ",
			wantErr: true,
		},
		{
			name:    "malformed xml returns error",
			rawXML:  "<rpc-reply><broken>",
			wantErr: true,
		},
		{
			name:    "netconf rpc-error returns error",
			rawXML:  rpcErrReply,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ifaces, err := ParseInterfaces(tc.rawXML)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ParseInterfaces() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if len(ifaces) != tc.wantCount {
				t.Fatalf("got %d interfaces, want %d", len(ifaces), tc.wantCount)
			}
			if ifaces[0].Description != tc.wantDesc {
				t.Errorf("ifaces[0].Description = %q, want %q", ifaces[0].Description, tc.wantDesc)
			}
			if got := ifaces[0].IPv4Display(); got != tc.wantFirstIP {
				t.Errorf("ifaces[0].IPv4Display() = %q, want %q", got, tc.wantFirstIP)
			}
			if got := ifaces[1].IPv4Display(); got != "unassigned" {
				t.Errorf("ifaces[1].IPv4Display() = %q, want %q", got, "unassigned")
			}
			wantLine0 := `GigabitEthernet1     enabled=true  ip=10.10.20.148 (255.255.255.0), 10.10.20.149 (255.255.255.0) desc="Uplink"`
			if got := ifaces[0].FormatLine(); got != wantLine0 {
				t.Errorf("ifaces[0].FormatLine() = %q, want %q", got, wantLine0)
			}
			wantLine1 := `GigabitEthernet2     enabled=false ip=unassigned`
			if got := ifaces[1].FormatLine(); got != wantLine1 {
				t.Errorf("ifaces[1].FormatLine() = %q, want %q", got, wantLine1)
			}
		})
	}
}
