package config

import "testing"

func TestTryLoadDevice(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    DeviceConfig
		wantErr bool
	}{
		{
			name: "valid_netconf_config",
			env: map[string]string{
				"DEVNET_NETCONF_PORT": "830",
				"DEVNET_HOST":         "sandbox-iosxe-latest-1.cisco.com",
				"DEVNET_USER":         "admin",
				"DEVNET_PASS":         "secret",
			},
			want: DeviceConfig{
				Host: "sandbox-iosxe-latest-1.cisco.com",
				User: "admin",
				Pass: "secret",
				Port: 830,
			},
		},
		{
			name: "missing_host_returns_error",
			env: map[string]string{
				"DEVNET_NETCONF_PORT": "830",
				"DEVNET_USER":         "admin",
				"DEVNET_PASS":         "secret",
			},
			wantErr: true,
		},
		{
			name: "non_numeric_port_returns_error",
			env: map[string]string{
				"DEVNET_NETCONF_PORT": "ssh",
				"DEVNET_HOST":         "sandbox.cisco.com",
				"DEVNET_USER":         "admin",
				"DEVNET_PASS":         "secret",
			},
			wantErr: true,
		},
		{
			name: "out_of_range_port_returns_error",
			env: map[string]string{
				"DEVNET_NETCONF_PORT": "70000",
				"DEVNET_HOST":         "sandbox.cisco.com",
				"DEVNET_USER":         "admin",
				"DEVNET_PASS":         "secret",
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, k := range []string{"DEVNET_NETCONF_PORT", "DEVNET_HOST", "DEVNET_USER", "DEVNET_PASS"} {
				t.Setenv(k, tc.env[k])
			}

			got, err := TryLoadDevice("DEVNET_NETCONF_PORT")
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
