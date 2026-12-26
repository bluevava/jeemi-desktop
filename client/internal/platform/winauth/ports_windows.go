//go:build windows

package winauth

import (
	"encoding/binary"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Network setup and exit cleanup target only the running core's listeners.
// Normal GUI controller requests connect directly without helper forwarding.
func OwnsTCP(pid uint32, port uint16, loopbackOnly bool) bool {
	if pid == 0 || port == 0 {
		return false
	}
	rows, ok := listeningTCP(windows.AF_INET, 24)
	if !ok {
		return false
	}
	for len(rows) > 0 {
		row := rows[:24]
		rows = rows[24:]
		if binary.LittleEndian.Uint32(row[20:]) != pid || binary.BigEndian.Uint16(row[8:10]) != port {
			continue
		}
		if !loopbackOnly || (row[4] == 127 && row[5] == 0 && row[6] == 0 && row[7] == 1) {
			return true
		}
	}
	return false
}

// TCPPortUnused checks both listener tables, including dual-stack sockets.
// An incomplete snapshot can never authorize changing the user's proxy.
func TCPPortUnused(port uint16) bool {
	for _, layout := range []struct {
		family       uintptr
		size, offset int
	}{
		{windows.AF_INET, 24, 8},   // MIB_TCPROW_OWNER_PID
		{windows.AF_INET6, 56, 20}, // MIB_TCP6ROW_OWNER_PID
	} {
		rows, ok := listeningTCP(layout.family, layout.size)
		if !ok || port == 0 {
			return false
		}
		for len(rows) > 0 {
			if binary.BigEndian.Uint16(rows[layout.offset:]) == port {
				return false
			}
			rows = rows[layout.size:]
		}
	}
	return true
}

func listeningTCP(family uintptr, stride int) ([]byte, bool) {
	procedure := windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")
	var size uint32
	result, _, _ := procedure.Call(0, uintptr(unsafe.Pointer(&size)), 0, family, 3, 0) // TCP_TABLE_OWNER_PID_LISTENER
	if result != uintptr(windows.ERROR_INSUFFICIENT_BUFFER) || size < 4 || size > 4<<20 {
		return nil, false
	}
	buffer := make([]byte, size)
	result, _, _ = procedure.Call(uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(&size)), 0, family, 3, 0)
	if result != 0 {
		return nil, false
	}
	count := int(binary.LittleEndian.Uint32(buffer))
	if count > (len(buffer)-4)/stride {
		return nil, false
	}
	return buffer[4 : 4+count*stride], true
}
