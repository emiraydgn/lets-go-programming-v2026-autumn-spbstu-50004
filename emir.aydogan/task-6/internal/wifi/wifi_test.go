package wifi

import (
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

func TestWiFiServiceListsNamesAndAddresses(t *testing.T) {
	first := net.HardwareAddr{0x02, 0x10, 0x20, 0x30, 0x40, 0x01}
	second := net.HardwareAddr{0x02, 0x10, 0x20, 0x30, 0x40, 0x02}

	handle := NewMockWiFiHandle(t)
	handle.On("Interfaces").Return([]*mdwifi.Interface{
		{Name: "en0", HardwareAddr: first},
		{Name: "en1", HardwareAddr: second},
	}, nil).Twice()
	service := New(handle)

	names, err := service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"en0", "en1"}, names)

	addresses, err := service.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
}
