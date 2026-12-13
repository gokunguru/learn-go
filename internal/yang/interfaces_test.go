package yang

import "testing"

func TestParseInterfaces(t *testing.T) {
	sampleReply := `<rpc-reply xmlns="urn:ietf:params:xml:ns:netconf:base:1.0" message-id="101">
		<data>
			<interfaces xmlns="urn:ietf:params:xml:ns:yang:ietf-interfaces">
				<interface>
					<name>GigabitEthernet1</name>
					<enabled>true</enabled>
					<ipv4 xmlns="urn:ietf:params:xml:ns:yang:ietf-ip">
						<address><ip>10.10.20.148</ip><netmask>255.255.255.0</netmask></address>
					</ipv4>
				</interface>
				<interface>
					<name>GigabitEthernet2</name>
					<enabled>false</enabled>
				</interface>
			</interfaces>
		</data>
	</rpc-reply>`

	tests := []struct {
		name        string
		rawXML      string
		wantCount   int
		wantFirstIP string
		wantErr     bool
	}{
		{
			name:        "valid catalyst 8000v reply",
			rawXML:      sampleReply,
			wantCount:   2,
			wantFirstIP: "10.10.20.148 (255.255.255.0)",
		},
		{
			name:    "empty payload returns error",
			rawXML:  "",
			wantErr: true,
		},
		{
			name:    "malformed xml returns error",
			rawXML:  "<rpc-reply><broken>",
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
			if got := ifaces[0].IPv4Display(); got != tc.wantFirstIP {
				t.Errorf("ifaces[0].IPv4Display() = %q, want %q", got, tc.wantFirstIP)
			}
			if got := ifaces[1].IPv4Display(); got != "unassigned" {
				t.Errorf("ifaces[1].IPv4Display() = %q, want %q", got, "unassigned")
			}
		})
	}
}
