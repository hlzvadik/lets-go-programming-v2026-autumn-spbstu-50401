package wifi

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

type mockWiFi struct {
	interfaces []*wifi.Interface
	err        error
}

func (m *mockWiFi) Interfaces() ([]*wifi.Interface, error) {
	return m.interfaces, m.err
}

func TestGetAddresses(t *testing.T) {
	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		err        error
		want       []net.HardwareAddr
		wantErr    bool
	}{
		{
			name: "success",
			interfaces: []*wifi.Interface{
				{HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}},
				{HardwareAddr: net.HardwareAddr{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}},
			},
			want: []net.HardwareAddr{
				{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
				{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF},
			},
		},
		{
			name: "empty interfaces",
			want: []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			err:     errors.New("wifi error"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := New(&mockWiFi{
				interfaces: tt.interfaces,
				err:        tt.err,
			})

			got, err := service.GetAddresses()

			if tt.wantErr {
				require.Error(t, err)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestGetNames(t *testing.T) {
	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		err        error
		want       []string
		wantErr    bool
	}{
		{
			name: "success",
			interfaces: []*wifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name: "empty interfaces",
			want: []string{},
		},
		{
			name:    "interfaces error",
			err:     errors.New("wifi error"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := New(&mockWiFi{
				interfaces: tt.interfaces,
				err:        tt.err,
			})

			got, err := service.GetNames()

			if tt.wantErr {
				require.Error(t, err)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, got)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
